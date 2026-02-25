import { ValidationError } from '../utils/errors.js';

export class BhavCopyController {
  constructor(bhavCopyService, logger) {
    this.bhavCopyService = bhavCopyService;
    this.logger = logger;
  }
  
  /**
   * Process BhavCopy data
   */
  process = async (req, res, next) => {
    try {
      const { flag } = req.query;
      
      if (!flag) {
        throw new ValidationError('flag parameter is required');
      }
      
      const userId = req.userId || 'anonymous';
      
      const result = await this.bhavCopyService.process(flag, userId);
      
      res.json({
        status: 'success',
        message: 'BhavCopy processed successfully',
        data: result
      });
    } catch (error) {
      next(error);
    }
  };
  
  /**
   * Fetch BhavCopy data
   */
  fetch = async (req, res, next) => {
    try {
      const { flag } = req.query;
      
      if (!flag) {
        throw new ValidationError('flag parameter is required');
      }
      
      const userId = req.userId || 'anonymous';
      
      const data = await this.bhavCopyService.fetch(flag, userId);
      
      res.json({
        status: 'success',
        message: 'BhavCopy data fetched successfully',
        data
      });
    } catch (error) {
      next(error);
    }
  };
}

export default BhavCopyController;
