import { ValidationError } from '../utils/errors.js';

export class SFTPController {
  constructor(sftpService, logger) {
    this.sftpService = sftpService;
    this.logger = logger;
  }
  
  /**
   * Browse SFTP directory
   */
  browse = async (req, res, next) => {
    try {
      const { path } = req.body;
      const userId = req.userId || 'anonymous';
      
      const files = await this.sftpService.listFiles(path || '', userId);
      
      res.json({
        status: 'success',
        message: 'Directory listed successfully',
        data: files
      });
    } catch (error) {
      // Add debug info if requested
      const debugMode = req.query.debug === '1' || process.env.DEBUG_SFTP_ERRORS === '1';
      
      if (debugMode && !error.statusCode) {
        error.details = { originalError: error.message };
      }
      
      next(error);
    }
  };
  
  /**
   * Download file from SFTP
   */
  downloadFile = async (req, res, next) => {
    try {
      const { path, file_name } = req.query;
      
      if (!path || !file_name) {
        throw new ValidationError('path and file_name are required');
      }
      
      const userId = req.userId || 'anonymous';
      
      // Set response headers for file download
      res.setHeader('Content-Type', 'application/octet-stream');
      res.setHeader('Content-Disposition', `attachment; filename="${file_name}"`);
      res.setHeader('Content-Transfer-Encoding', 'binary');
      res.setHeader('Cache-Control', 'no-cache, no-store, must-revalidate');
      res.setHeader('Pragma', 'no-cache');
      res.setHeader('Expires', '0');
      
      // Stream file to response
      await this.sftpService.downloadFile(path, file_name, userId, res);
    } catch (error) {
      // Headers may already be sent
      if (!res.headersSent) {
        const debugMode = req.query.debug === '1' || process.env.DEBUG_SFTP_ERRORS === '1';
        
        if (debugMode && !error.statusCode) {
          error.details = { originalError: error.message };
        }
        
        next(error);
      } else {
        this.logger.error('Error during SFTP file download (headers already sent)', {
          error: error.message,
          path,
          file_name,
          userId: req.userId
        });
        res.end();
      }
    }
  };
}

export default SFTPController;
