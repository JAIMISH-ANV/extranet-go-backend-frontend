export class SFTPService {
  constructor(sftpRepo, logger) {
    this.sftpRepo = sftpRepo;
    this.logger = logger;
  }
  
  /**
   * List files in SFTP directory
   */
  async listFiles(path, userId = 'anonymous') {
    try {
      this.logger.info('Listing SFTP files', { 
        path, 
        userId 
      });
      
      const rawFiles = await this.sftpRepo.listFiles(path);
      
      // Transform to match expected format
      const files = rawFiles.map(file => ({
        name: file.name,
        type: file.type,
        is_download: false, // Default value
        size: file.size,
        modifyTime: file.modifyTime
      }));
      
      this.logger.info('SFTP files listed successfully', { 
        count: files.length,
        userId 
      });
      
      return files;
    } catch (error) {
      this.logger.error('Failed to list SFTP files', {
        path,
        userId,
        error: error.message
      });
      throw error;
    }
  }
  
  /**
   * Download file from SFTP
   */
  async downloadFile(path, fileName, userId, responseStream) {
    try {
      this.logger.info('Downloading SFTP file', { 
        path, 
        fileName, 
        userId 
      });
      
      await this.sftpRepo.downloadFile(path, fileName, responseStream);
      
      this.logger.info('SFTP file download completed', { 
        fileName, 
        userId 
      });
    } catch (error) {
      this.logger.error('Failed to download SFTP file', {
        path,
        fileName,
        userId,
        error: error.message
      });
      throw error;
    }
  }
}

export default SFTPService;
