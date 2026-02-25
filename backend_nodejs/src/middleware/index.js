import { isAppError } from '../utils/errors.js';
import crypto from 'crypto';

/**
 * Add request ID to all requests
 */
export function requestId(req, res, next) {
  req.requestId = crypto.randomUUID();
  res.setHeader('X-Request-ID', req.requestId);
  next();
}

/**
 * Authentication middleware - supports Bearer token or api_type query param
 */
export function auth(authService) {
  return async (req, res, next) => {
    try {
      // Check for api_type query parameter first
      const apiType = req.query.api_type;
      if (apiType && authService.isApiTypeAllowed(apiType)) {
        req.userId = apiType;
        req.authenticated = true;
        return next();
      }
      
      // Check for Bearer token
      const authHeader = req.headers.authorization;
      if (!authHeader || !authHeader.startsWith('Bearer ')) {
        return res.status(401).json({
          status: 'error',
          message: 'Authentication required. Provide Bearer token or api_type query parameter.',
          request_id: req.requestId
        });
      }
      
      const token = authHeader.substring(7); // Remove 'Bearer ' prefix
      
      // Verify token with ERP system
      const userId = await authService.verifyUser(token);
      req.userId = userId;
      req.authenticated = true;
      
      next();
    } catch (error) {
      const statusCode = isAppError(error) ? error.statusCode : 401;
      res.status(statusCode).json({
        status: 'error',
        message: error.message || 'Authentication failed',
        request_id: req.requestId
      });
    }
  };
}

/**
 * Request logging middleware
 */
export function requestLogger(logger) {
  return (req, res, next) => {
    const start = Date.now();
    
    res.on('finish', () => {
      const duration = Date.now() - start;
      logger.info('Request completed', {
        method: req.method,
        path: req.path,
        status: res.statusCode,
        duration: `${duration}ms`,
        requestId: req.requestId,
        userId: req.userId || 'anonymous'
      });
    });
    
    next();
  };
}

/**
 * Error handling middleware
 */
export function errorHandler(logger) {
  return (err, req, res, next) => {
    // Log error
    logger.error('Request error', {
      error: err.message,
      stack: err.stack,
      requestId: req.requestId,
      method: req.method,
      path: req.path
    });
    
    // Determine status code
    const statusCode = isAppError(err) ? err.statusCode : 500;
    
    // Send error response
    res.status(statusCode).json({
      status: 'error',
      message: err.message || 'Internal server error',
      error_code: err.errorCode || 'INTERNAL_ERROR',
      request_id: req.requestId,
      ...(process.env.NODE_ENV === 'development' && { stack: err.stack })
    });
  };
}

/**
 * CORS middleware
 */
export function corsMiddleware() {
  return (req, res, next) => {
    res.header('Access-Control-Allow-Origin', '*');
    res.header('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, OPTIONS');
    res.header('Access-Control-Allow-Headers', 'Origin, X-Requested-With, Content-Type, Accept, Authorization');
    
    if (req.method === 'OPTIONS') {
      return res.sendStatus(200);
    }
    
    next();
  };
}

export default {
  requestId,
  auth,
  requestLogger,
  errorHandler,
  corsMiddleware
};
