import { ValidationError, isAppError } from '../utils/errors.js';
import path from 'path';

export class ExtranetController {
  constructor(extranetService, logger) {
    this.extranetService = extranetService;
    this.logger = logger;
  }
  
  /**
   * List files from NSE Extranet
   */
  listFiles = async (req, res, next) => {
    try {
      const { outer, segment, path, page, per_page } = req.body;
      
      // Validate required fields
      if (!outer || !segment) {
        throw new ValidationError('outer and segment are required fields');
      }
      
      const userId = req.userId || 'anonymous';
      
      // Fetch files
      const files = await this.extranetService.listFiles(outer, segment, path || '', userId);
      
      // Handle pagination if requested
      if (page || per_page) {
        const pageNum = parseInt(page) || 1;
        const perPage = Math.min(parseInt(per_page) || 50, 1000);
        
        const startIdx = (pageNum - 1) * perPage;
        const endIdx = startIdx + perPage;
        const paginatedFiles = files.slice(startIdx, endIdx);
        
        return res.json({
          status: 'success',
          message: 'Files fetched successfully',
          data: paginatedFiles,
          pagination: {
            page: pageNum,
            per_page: perPage,
            total: files.length,
            total_pages: Math.ceil(files.length / perPage)
          },
          meta: {
            outer,
            segment,
            path: path || ''
          },
          request_id: req.requestId,
          timestamp: new Date().toISOString()
        });
      }
      
      // Return all files without pagination
      res.json({
        status: 'success',
        message: 'Files fetched successfully',
        data: files,
        meta: {
          total_files: files.length,
          outer,
          segment,
          path: path || ''
        },
        request_id: req.requestId,
        timestamp: new Date().toISOString()
      });
    } catch (error) {
      next(error);
    }
  };
  
  /**
   * Download file from NSE Extranet
   */
  downloadFile = async (req, res, next) => {
    try {
      // Support both wildcard path param and query params
      let fileId = req.params.fileId || req.params[0]; // Wildcard param
      
      if (!fileId) {
        // Try query params
        const filePath = req.query.path;
        const fileName = req.query.file_name;
        
        if (filePath && fileName) {
          fileId = filePath.endsWith('/') 
            ? filePath + fileName 
            : filePath.replace(/^\//, '') + '/' + fileName;
        }
      }
      
      // Trim leading slash
      fileId = fileId?.replace(/^\//, '');
      
      if (!fileId) {
        throw new ValidationError('File ID is required');
      }
      
      const userId = req.userId || 'anonymous';
      const fileName = path.basename(fileId);
      
      // Increase socket timeout for large file downloads (10 min)
      req.socket.setTimeout(600000);
      
      // Set response headers for file download
      res.setHeader('Content-Type', 'application/octet-stream');
      res.setHeader('Content-Disposition', `attachment; filename="${fileName}"`);
      res.setHeader('Content-Transfer-Encoding', 'binary');
      
      // Stream file to response
      await this.extranetService.downloadFile(fileId, userId, res);
    } catch (error) {
      // Headers may already be sent, so we can't send JSON error
      if (!res.headersSent) {
        next(error);
      } else {
        this.logger.error('Error during file download (headers already sent)', {
          error: error.message,
          userId: req.userId
        });
        res.end();
      }
    }
  };
}

export default ExtranetController;
