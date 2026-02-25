import express from 'express';
import compression from 'compression';
import helmet from 'helmet';
import morgan from 'morgan';
import { loadConfig } from './config/config.js';
import { createLogger } from './utils/logger.js';
import { initDatabase, closeDatabase } from './database/db.js';
import { initRedis, closeRedis } from './database/redis.js';

// Repositories
import { ExtranetRepository } from './repositories/extranet.repository.js';
import { SFTPRepository } from './repositories/sftp.repository.js';
import { AuthRepository } from './repositories/auth.repository.js';
import { HealthRepository } from './repositories/health.repository.js';

// Services
import { ExtranetService } from './services/extranet.service.js';
import { SFTPService } from './services/sftp.service.js';
import { AuthService } from './services/auth.service.js';
import { HealthService } from './services/health.service.js';
import { BhavCopyService } from './services/bhavcopy.service.js';

// Controllers
import { ExtranetController } from './controllers/extranet.controller.js';
import { SFTPController } from './controllers/sftp.controller.js';
import { BhavCopyController } from './controllers/bhavcopy.controller.js';
import { HealthController } from './controllers/health.controller.js';

// Routes and middleware
import { createRoutes } from './routes/index.js';
import * as middleware from './middleware/index.js';

let server;
let sftpRepo;

async function startServer() {
  try {
    // Load configuration
    const config = loadConfig();
    
    // Pass environment info to logger config
    const loggerConfig = {
      ...config.logger,
      environment: config.server.environment
    };
    const logger = createLogger(loggerConfig);
    
    logger.info('🚀 Starting Extranet Node.js Backend', {
      environment: config.server.environment,
      port: config.server.port,
      runtime: 'Node.js',
      version: process.version
    });
    
    // Initialize database connections
    await initDatabase(config, logger);
    await initRedis(config, logger);
    
    // Initialize repositories
    const extranetRepo = new ExtranetRepository(config, logger);
    sftpRepo = new SFTPRepository(config, logger);
    const authRepo = new AuthRepository(config, logger);
    const healthRepo = new HealthRepository(config, logger);
    
    // Initialize services
    const extranetService = new ExtranetService(extranetRepo, logger);
    const sftpService = new SFTPService(sftpRepo, logger);
    const authService = new AuthService(authRepo, logger);
    const healthService = new HealthService(healthRepo, logger);
    const bhavCopyService = new BhavCopyService(logger);
    
    // Initialize controllers
    const controllers = {
      extranet: new ExtranetController(extranetService, logger),
      sftp: new SFTPController(sftpService, logger),
      bhavcopy: new BhavCopyController(bhavCopyService, logger),
      health: new HealthController(healthService, logger)
    };
    
    // Create Express app
    const app = express();
    
    // Security middleware
    app.use(helmet({
      contentSecurityPolicy: false // Disable CSP for file downloads
    }));
    
    // Compression middleware (skip download endpoints to avoid corrupting binary files)
    app.use(compression({
      filter: (req, res) => {
        if (req.path.includes('/download')) {
          return false;
        }
        return compression.filter(req, res);
      }
    }));
    
    // CORS
    app.use(middleware.corsMiddleware());
    
    // Body parsing middleware
    app.use(express.json({ limit: '10mb' }));
    app.use(express.urlencoded({ extended: true, limit: '10mb' }));
    
    // HTTP request logging with Morgan (pretty format in development)
    if (config.server.environment === 'development') {
      app.use(morgan('dev'));
    } else {
      // Log to winston in production
      app.use(morgan('combined', {
        stream: {
          write: (message) => logger.info(message.trim())
        }
      }));
    }
    
    // Request middleware
    app.use(middleware.requestId);
    app.use(middleware.requestLogger(logger));
    
    // API routes
    const apiRouter = createRoutes(controllers, middleware, authService);
    app.use('/api/v1', apiRouter);
    
    // Root endpoint
    app.get('/', (req, res) => {
      res.json({
        name: 'Extranet Node.js Backend API',
        version: '1.0.0',
        status: 'running',
        runtime: 'Node.js',
        nodeVersion: process.version,
        environment: config.server.environment
      });
    });
    
    // 404 handler
    app.use((req, res) => {
      res.status(404).json({
        status: 'error',
        message: 'Endpoint not found',
        path: req.path
      });
    });
    
    // Error handling middleware (must be last)
    app.use(middleware.errorHandler(logger));
    
    // Start HTTP server
    const host = config.server.host || '0.0.0.0';
    server = app.listen(config.server.port, host, () => {
      const displayHost = host === '0.0.0.0' ? 'localhost' : host;
      const url = `http://${displayHost}:${config.server.port}`;
      
      console.log(`\n${'='.repeat(60)}`);
      console.log(`🚀 Server is running!`);
      console.log(`${'='.repeat(60)}`);
      console.log(`📍 Local:            http://localhost:${config.server.port}`);
      console.log(`🌐 Network:          http://${host}:${config.server.port}`);
      console.log(`📝 Environment:      ${config.server.environment}`);
      console.log(`📊 Logging:          Winston + Morgan`);
      console.log(`⏰ Started at:       ${new Date().toLocaleString()}`);
      console.log(`${'='.repeat(60)}\n`);
      
      logger.info('✅ Server started successfully', {
        localUrl: `http://localhost:${config.server.port}`,
        networkUrl: `http://${host}:${config.server.port}`,
        environment: config.server.environment,
        nodeVersion: process.version,
        platform: process.platform,
        status: 'ready'
      });
    });
    
    // Increase timeout for long-running operations (match Go backend's 600s)
    server.timeout = Math.max(config.server.write_timeout_ms || 600000, 600000);
    server.keepAliveTimeout = config.server.idle_timeout_ms || 120000;
    
    // Graceful shutdown handlers
    const shutdown = async (signal) => {
      logger.info(`Received ${signal}, starting graceful shutdown...`);
      
      // Stop accepting new requests
      server.close(async () => {
        logger.info('HTTP server closed');
        
        try {
          // Close SFTP connections
          if (sftpRepo) {
            await sftpRepo.closeAll();
          }
          
          // Close database connections
          await closeRedis();
          await closeDatabase();
          
          logger.info('All connections closed, exiting');
          process.exit(0);
        } catch (error) {
          logger.error('Error during shutdown', { error: error.message });
          process.exit(1);
        }
      });
      
      // Force exit after 30 seconds
      setTimeout(() => {
        logger.error('Forced shutdown after timeout');
        process.exit(1);
      }, 30000);
    };
    
    process.on('SIGTERM', () => shutdown('SIGTERM'));
    process.on('SIGINT', () => shutdown('SIGINT'));
    
    // Handle uncaught errors
    process.on('uncaughtException', (error) => {
      logger.error('Uncaught exception', { error: error.message, stack: error.stack });
      shutdown('uncaughtException');
    });
    
    process.on('unhandledRejection', (reason, promise) => {
      logger.error('Unhandled promise rejection', { reason, promise });
      shutdown('unhandledRejection');
    });
    
  } catch (error) {
    console.error('Failed to start server:', error);
    process.exit(1);
  }
}

// Start the server
startServer();
