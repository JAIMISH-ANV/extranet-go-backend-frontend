export class AuthService {
  constructor(authRepo, logger) {
    this.authRepo = authRepo;
    this.logger = logger;
  }
  
  /**
   * Verify user token with ERP system
   */
  async verifyUser(token) {
    try {
      this.logger.info('Verifying user token');
      
      const userId = await this.authRepo.verifyUserToken(token);
      
      this.logger.info('User verified successfully', { userId });
      
      return userId;
    } catch (error) {
      this.logger.error('User verification failed', {
        error: error.message
      });
      throw error;
    }
  }
  
  /**
   * Check if API type is allowed
   */
  isApiTypeAllowed(apiType) {
    return this.authRepo.isApiTypeAllowed(apiType);
  }
}

export default AuthService;
