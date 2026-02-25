export class HealthController {
  constructor(healthService, logger) {
    this.healthService = healthService;
    this.logger = logger;
  }
  
  /**
   * Health check endpoint
   */
  check = async (req, res, next) => {
    try {
      const status = await this.healthService.check();
      
      const statusCode = status.healthy ? 200 : 503;
      
      res.status(statusCode).json(status);
    } catch (error) {
      next(error);
    }
  };
}

export default HealthController;
