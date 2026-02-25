import { createClient } from 'redis';

let redisClient = null;

/**
 * Initialize Redis connection
 */
export async function initRedis(config, logger) {
  try {
    const redisConfig = {
      socket: {
        host: config.redis.host,
        port: config.redis.port,
        connectTimeout: 5000,
        reconnectStrategy: (retries) => {
          // Stop retrying after 3 attempts
          if (retries > 3) {
            logger.warn('Redis connection failed after 3 attempts. Continuing without Redis cache.');
            return false; // Stop retrying
          }
          return Math.min(retries * 1000, 3000);
        }
      }
    };
    
    if (config.redis.password) {
      redisConfig.password = config.redis.password;
    }
    
    if (config.redis.db) {
      redisConfig.database = config.redis.db;
    }
    
    redisClient = createClient(redisConfig);
    
    redisClient.on('error', (err) => {
      logger.warn('Redis error (cache will be disabled)', { error: err.message });
    });
    
    redisClient.on('connect', () => {
      logger.info('Redis client connecting...');
    });
    
    redisClient.on('ready', () => {
      logger.info('✓ Redis client ready', {
        host: config.redis.host,
        port: config.redis.port
      });
    });
    
    await redisClient.connect();
    
    return redisClient;
  } catch (error) {
    logger.warn('Failed to initialize Redis (continuing without cache)', { 
      error: error.message,
      host: config.redis.host,
      port: config.redis.port
    });
    // Don't throw - Redis is optional for caching
    return null;
  }
}

/**
 * Get Redis client instance
 */
export function getRedisClient() {
  return redisClient;
}

/**
 * Close Redis connection
 */
export async function closeRedis() {
  if (redisClient) {
    await redisClient.quit();
    redisClient = null;
  }
}

/**
 * Check Redis health
 */
export async function checkRedisHealth() {
  if (!redisClient || !redisClient.isOpen) {
    return false;
  }
  
  try {
    const pong = await redisClient.ping();
    return pong === 'PONG';
  } catch (error) {
    return false;
  }
}

export default {
  initRedis,
  getRedisClient,
  closeRedis,
  checkRedisHealth
};
