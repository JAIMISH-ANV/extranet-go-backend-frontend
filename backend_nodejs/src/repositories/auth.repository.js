import axios from 'axios';
import { AuthenticationError } from '../utils/errors.js';

export class AuthRepository {
  constructor(config, logger) {
    this.config = config;
    this.logger = logger;
    
    this.client = axios.create({
      timeout: 10000
    });
  }
  
  /**
   * Verify user token with ERP system
   */
  async verifyUserToken(token) {
    if (!token) {
      throw new AuthenticationError('Token is required');
    }
    
    try {
      this.logger.info('Verifying user token with ERP', {
        url: this.config.auth.erp_verify_url
      });
      
      const response = await this.client.post(
        this.config.auth.erp_verify_url,
        {},
        {
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
          }
        }
      );
      
      if (response.status === 200 && response.data) {
        this.logger.info('Token verification successful');
        
        // Extract user ID from response
        const userId = response.data.user_id || 
                      response.data.userId || 
                      response.data.id || 
                      'unknown';
        
        return userId;
      }
      
      throw new AuthenticationError('Invalid token response from ERP');
    } catch (error) {
      if (error instanceof AuthenticationError) {
        throw error;
      }
      
      this.logger.error('Token verification failed', {
        error: error.message,
        status: error.response?.status
      });
      
      if (error.response?.status === 401 || error.response?.status === 403) {
        throw new AuthenticationError('Invalid or expired token');
      }
      
      throw new AuthenticationError('Token verification failed', error.message);
    }
  }
  
  /**
   * Check if API type is allowed (scheduler, erp)
   */
  isApiTypeAllowed(apiType) {
    const allowedTypes = ['scheduler', 'erp'];
    return allowedTypes.includes(apiType?.toLowerCase());
  }
}

export default AuthRepository;
