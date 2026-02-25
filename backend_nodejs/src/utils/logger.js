import winston from 'winston';

/**
 * Create logger instance with configuration
 */
export function createLogger(config) {
  const { level = 'info', format = 'json', output_path, error_path } = config;
  
  const transports = [];
  const isDevelopment = config.environment === 'development' || process.env.NODE_ENV === 'development';
  
  // Console transport - use pretty format in development, JSON in production
  if (format === 'json' && !isDevelopment) {
    transports.push(new winston.transports.Console({
      format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.json()
      )
    }));
  } else {
    // Pretty format for development
    transports.push(new winston.transports.Console({
      format: winston.format.combine(
        winston.format.colorize({ all: true }),
        winston.format.timestamp({ format: 'YYYY-MM-DD HH:mm:ss' }),
        winston.format.printf(({ timestamp, level, message, ...meta }) => {
          let metaStr = '';
          if (Object.keys(meta).length > 0 && Object.keys(meta).filter(k => k !== 'timestamp').length > 0) {
            metaStr = ' ' + JSON.stringify(meta, null, 2);
          }
          return `${timestamp} ${level}: ${message}${metaStr}`;
        })
      )
    }));
  }
  
  // File transports
  if (output_path) {
    transports.push(new winston.transports.File({ 
      filename: output_path,
      format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.json()
      )
    }));
  }
  
  if (error_path) {
    transports.push(new winston.transports.File({ 
      filename: error_path,
      level: 'error',
      format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.json()
      )
    }));
  }
  
  const logger = winston.createLogger({
    level,
    transports
  });
  
  // Add helper methods
  logger.withUserID = function(userId) {
    return {
      info: (msg, meta = {}) => logger.info(msg, { ...meta, userId }),
      warn: (msg, meta = {}) => logger.warn(msg, { ...meta, userId }),
      error: (msg, meta = {}) => logger.error(msg, { ...meta, userId }),
      debug: (msg, meta = {}) => logger.debug(msg, { ...meta, userId })
    };
  };
  
  return logger;
}

export default createLogger;
