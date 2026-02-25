import { checkDatabaseHealth } from '../database/db.js';
import { checkRedisHealth } from '../database/redis.js';

export class HealthRepository {
  constructor(config, logger) {
    this.config = config;
    this.logger = logger;
  }
  
  /**
   * Check database connectivity
   */
  async checkDatabase() {
    try {
      return await checkDatabaseHealth();
    } catch (error) {
      this.logger.error('Database health check failed', { error: error.message });
      return false;
    }
  }
  
  /**
   * Check Redis connectivity
   */
  async checkRedis() {
    try {
      return await checkRedisHealth();
    } catch (error) {
      this.logger.error('Redis health check failed', { error: error.message });
      return false;
    }
  }
}

export default HealthRepository;
