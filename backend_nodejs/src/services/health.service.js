export class HealthService {
  constructor(healthRepo, logger) {
    this.healthRepo = healthRepo;
    this.logger = logger;
  }
  
  /**
   * Check health of all dependencies
   */
  async check() {
    const status = {
      healthy: true,
      version: '1.0.0',
      dependencies: {}
    };
    
    // Check database
    try {
      const dbHealthy = await this.healthRepo.checkDatabase();
      status.dependencies.database = {
        status: dbHealthy ? 'healthy' : 'unhealthy'
      };
      
      if (!dbHealthy) {
        status.healthy = false;
      }
    } catch (error) {
      status.healthy = false;
      status.dependencies.database = {
        status: 'unhealthy',
        error: error.message
      };
    }
    
    // Check Redis
    try {
      const redisHealthy = await this.healthRepo.checkRedis();
      status.dependencies.redis = {
        status: redisHealthy ? 'healthy' : 'unhealthy'
      };
      
      if (!redisHealthy) {
        status.healthy = false;
      }
    } catch (error) {
      status.healthy = false;
      status.dependencies.redis = {
        status: 'unhealthy',
        error: error.message
      };
    }
    
    return status;
  }
}

export default HealthService;
