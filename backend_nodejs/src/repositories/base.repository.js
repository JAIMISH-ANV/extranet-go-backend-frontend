/**
 * Base Repository Pattern
 * Provides common functionality for all repositories
 */
export class BaseRepository {
  constructor(logger) {
    this.logger = logger;
  }

  /**
   * Log repository action
   */
  logAction(action, metadata = {}) {
    this.logger.debug(`Repository action: ${action}`, metadata);
  }

  /**
   * Log error
   */
  logError(action, error, metadata = {}) {
    this.logger.error(`Repository error: ${action}`, {
      ...metadata,
      error: error.message,
      stack: error.stack
    });
  }

  /**
   * Handle database error
   */
  handleDatabaseError(error, context) {
    this.logError(context, error);
    throw error;
  }

  /**
   * Execute with error handling
   */
  async executeWithErrorHandling(action, fn, context = {}) {
    try {
      this.logAction(action, context);
      return await fn();
    } catch (error) {
      this.handleDatabaseError(error, action);
    }
  }
}

export default BaseRepository;
