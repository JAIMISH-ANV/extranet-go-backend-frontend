import dotenv from 'dotenv';
import { ENVIRONMENTS, LOG_LEVELS } from '../constants/index.js';

// Load environment variables
dotenv.config();

/**
 * Environment Configuration
 * Centralized environment variable access with validation and defaults
 */

class EnvironmentConfig {
  constructor() {
    this.validateRequired();
  }

  // Server Configuration
  get nodeEnv() {
    return process.env.NODE_ENV || ENVIRONMENTS.DEVELOPMENT;
  }

  get isDevelopment() {
    return this.nodeEnv === ENVIRONMENTS.DEVELOPMENT;
  }

  get isProduction() {
    return this.nodeEnv === ENVIRONMENTS.PRODUCTION;
  }

  get isTest() {
    return this.nodeEnv === ENVIRONMENTS.TEST;
  }

  get port() {
    return parseInt(process.env.PORT, 10) || 8085;
  }

  // Database Configuration
  get database() {
    return {
      host: process.env.DATABASE_HOST || '192.168.102.125',
      port: parseInt(process.env.DATABASE_PORT, 10) || 1433,
      database: process.env.DATABASE_NAME || 'RTRMS',
      databaseRms: process.env.DATABASE_RMS || 'RMS',
      username: process.env.DATABASE_USER || 'sa',
      password: process.env.DATABASE_PASSWORD || '',
      driver: process.env.DATABASE_DRIVER || 'ODBC Driver 17 for SQL Server',
      maxOpenConns: parseInt(process.env.DATABASE_MAX_OPEN_CONNS, 10) || 25,
      maxIdleConns: parseInt(process.env.DATABASE_MAX_IDLE_CONNS, 10) || 5,
      connMaxLifetime: process.env.DATABASE_CONN_MAX_LIFETIME || '1h',
      connMaxIdleTime: process.env.DATABASE_CONN_MAX_IDLE_TIME || '10m'
    };
  }

  // Redis Configuration
  get redis() {
    return {
      host: process.env.REDIS_HOST || '192.168.119.197',
      port: parseInt(process.env.REDIS_PORT, 10) || 6379,
      password: process.env.REDIS_PASSWORD || '',
      db: parseInt(process.env.REDIS_DB, 10) || 0,
      poolSize: parseInt(process.env.REDIS_POOL_SIZE, 10) || 10,
      enabled: process.env.REDIS_ENABLED !== 'false' // Enable by default
    };
  }

  // NSE Extranet Configuration
  get extranet() {
    return {
      baseUrl: process.env.NSE_EXTRANET_BASE_URL || 'https://www.connect2nse.com/extranet-api',
      memberCode: process.env.NSE_MEMBER_CODE || '',
      loginId: process.env.NSE_LOGIN_ID || '',
      password: process.env.NSE_PASSWORD || '',
      timeout: process.env.NSE_TIMEOUT || '120s',
      maxRetries: parseInt(process.env.NSE_MAX_RETRIES, 10) || 3,
      retryDelay: process.env.NSE_RETRY_DELAY || '5s',
      tokenExpiry: process.env.NSE_TOKEN_EXPIRY || '10h'
    };
  }

  // SFTP Configuration
  get sftp() {
    return {
      host: process.env.SFTP_HOST || '',
      port: parseInt(process.env.SFTP_PORT, 10) || 22,
      username: process.env.SFTP_USERNAME || '',
      password: process.env.SFTP_PASSWORD || '',
      maxConns: parseInt(process.env.SFTP_MAX_CONNS, 10) || 10,
      idleTimeout: process.env.SFTP_IDLE_TIMEOUT || '5m',
      timeout: process.env.SFTP_TIMEOUT || '30s'
    };
  }

  // Authentication Configuration
  get auth() {
    return {
      jwtSecret: process.env.AUTH_JWT_SECRET || 'default-secret-change-in-production',
      tokenExpiry: process.env.AUTH_TOKEN_EXPIRY || '24h',
      erpVerifyUrl: process.env.AUTH_ERP_VERIFY_URL || '',
      allowedRoles: this._parseArray(process.env.AUTH_ALLOWED_ROLES) || ['user', 'admin', 'scheduler', 'erp']
    };
  }

  // Logger Configuration
  get logger() {
    return {
      level: process.env.LOG_LEVEL || LOG_LEVELS.INFO,
      format: process.env.LOG_FORMAT || 'json',
      outputPath: process.env.LOG_OUTPUT_PATH || '',
      errorPath: process.env.LOG_ERROR_PATH || '',
      enableConsole: process.env.LOG_ENABLE_CONSOLE !== 'false'
    };
  }

  // Circuit Breaker Configuration
  get circuit() {
    return {
      maxRequests: parseInt(process.env.CIRCUIT_MAX_REQUESTS, 10) || 5,
      interval: process.env.CIRCUIT_INTERVAL || '60s',
      timeout: process.env.CIRCUIT_TIMEOUT || '60s'
    };
  }

  // Server Timeouts
  get timeouts() {
    return {
      read: process.env.SERVER_READ_TIMEOUT || '120s',
      write: process.env.SERVER_WRITE_TIMEOUT || '120s',
      idle: process.env.SERVER_IDLE_TIMEOUT || '120s'
    };
  }

  // CORS Configuration
  get cors() {
    return {
      origin: this._parseArray(process.env.CORS_ORIGIN) || '*',
      credentials: process.env.CORS_CREDENTIALS === 'true',
      maxAge: parseInt(process.env.CORS_MAX_AGE, 10) || 86400
    };
  }

  // Rate Limiting
  get rateLimit() {
    return {
      enabled: process.env.RATE_LIMIT_ENABLED === 'true',
      windowMs: parseInt(process.env.RATE_LIMIT_WINDOW_MS, 10) || 60000, // 1 minute
      maxRequests: parseInt(process.env.RATE_LIMIT_MAX_REQUESTS, 10) || 100
    };
  }

  // Feature Flags
  get features() {
    return {
      enableSwagger: process.env.FEATURE_SWAGGER !== 'false',
      enableMetrics: process.env.FEATURE_METRICS === 'true',
      enableCache: process.env.FEATURE_CACHE !== 'false',
      debugMode: process.env.DEBUG_MODE === 'true'
    };
  }

  // Validate required environment variables
  validateRequired() {
    const required = [];

    // Add validation if needed
    if (this.isProduction) {
      if (!process.env.DATABASE_PASSWORD) {
        required.push('DATABASE_PASSWORD');
      }
      if (!process.env.AUTH_JWT_SECRET || process.env.AUTH_JWT_SECRET === 'default-secret-change-in-production') {
        required.push('AUTH_JWT_SECRET');
      }
    }

    if (required.length > 0) {
      throw new Error(`Missing required environment variables: ${required.join(', ')}`);
    }
  }

  // Helper to parse comma-separated string to array
  _parseArray(value) {
    if (!value) return null;
    if (Array.isArray(value)) return value;
    return value.split(',').map(v => v.trim()).filter(v => v);
  }

  // Get all config (useful for debugging)
  getAll() {
    return {
      nodeEnv: this.nodeEnv,
      port: this.port,
      database: this.database,
      redis: { ...this.redis, password: '***' },
      extranet: { ...this.extranet, password: '***' },
      sftp: { ...this.sftp, password: '***' },
      auth: { ...this.auth, jwtSecret: '***' },
      logger: this.logger,
      circuit: this.circuit,
      timeouts: this.timeouts,
      cors: this.cors,
      rateLimit: this.rateLimit,
      features: this.features
    };
  }
}

// Export singleton instance
export const env = new EnvironmentConfig();

export default env;
