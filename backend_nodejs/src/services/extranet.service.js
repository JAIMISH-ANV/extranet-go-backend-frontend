export class ExtranetService {
  constructor(extranetRepo, logger) {
    this.extranetRepo = extranetRepo;
    this.logger = logger;
  }
  
  /**
   * List files from NSE Extranet API with enhanced metadata
   */
  async listFiles(outer, segment, path, userId = 'anonymous') {
    try {
      this.logger.info('Listing extranet files', { 
        outer, 
        segment, 
        path, 
        userId 
      });
      
      const rawFiles = await this.extranetRepo.listFiles(outer, segment, path);
      
      // Transform to match expected format
      const files = rawFiles.map(file => {
        const fileInfo = {
          name: file.name || '',
          lastUpdated: file.lastUpdated || '',
          size: file.size || 0,
          is_download: false, // Always false as per Python implementation
          is_folder: false
        };
        
        // Determine if it's a folder based on type field
        if (file.type) {
          fileInfo.is_folder = file.type.toLowerCase() === 'folder';
        } else {
          // Fallback: check for file extension
          fileInfo.is_folder = !this.hasFileExtension(file.name);
        }
        
        return fileInfo;
      });
      
      // Sort by date (descending - newest first)
      files.sort((a, b) => {
        const dateA = new Date(a.lastUpdated);
        const dateB = new Date(b.lastUpdated);
        return dateB - dateA; // Descending order
      });
      
      this.logger.info('Files listed successfully', { 
        count: files.length,
        userId 
      });
      
      return files;
    } catch (error) {
      this.logger.error('Failed to list files', {
        outer,
        segment,
        path,
        userId,
        error: error.message
      });
      throw error;
    }
  }
  
  /**
   * Check if filename has a file extension
   */
  hasFileExtension(name) {
    const fileExtensions = [
      '.csv', '.gz', '.zip', '.txt', '.dat', '.pdf',
      '.xls', '.xlsx', '.xml', '.json', '.html', '.htm',
      '.log'
    ];
    
    const nameLower = name.toLowerCase();
    
    for (const ext of fileExtensions) {
      if (nameLower.endsWith(ext)) {
        return true;
      }
    }
    
    // Check for compound extensions
    if (name.includes('.')) {
      const parts = name.split('.');
      if (parts.length >= 2) {
        const lastPart = parts[parts.length - 1];
        if (lastPart.length >= 2 && lastPart.length <= 5) {
          return true;
        }
      }
    }
    
    return false;
  }
  
  /**
   * Download file from NSE Extranet
   */
  async downloadFile(fileId, userId, responseStream) {
    try {
      this.logger.info('Downloading extranet file', { 
        fileId, 
        userId 
      });
      
      await this.extranetRepo.downloadFile(fileId, responseStream);
      
      this.logger.info('File download completed', { 
        fileId, 
        userId 
      });
    } catch (error) {
      this.logger.error('Failed to download file', {
        fileId,
        userId,
        error: error.message
      });
      throw error;
    }
  }
}

export default ExtranetService;
