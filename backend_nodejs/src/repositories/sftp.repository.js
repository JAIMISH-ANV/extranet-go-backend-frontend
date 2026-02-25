import SftpClient from 'ssh2-sftp-client';
import path from 'path';

export class SFTPRepository {
  constructor(config, logger) {
    this.config = config;
    this.logger = logger;
    this.connectionPool = [];
    this.maxConnections = config.sftp.max_conns || 10;
  }
  
  /**
   * Get or create an SFTP connection
   */
  async getConnection() {
    // Try to get an existing connection from pool
    if (this.connectionPool.length > 0) {
      const conn = this.connectionPool.pop();
      if (conn && conn.sftp) {
        return conn;
      }
    }
    
    // Create new connection
    const sftp = new SftpClient();
    
    try {
      await sftp.connect({
        host: this.config.sftp.host,
        port: this.config.sftp.port,
        username: this.config.sftp.username,
        password: this.config.sftp.password,
        readyTimeout: this.config.sftp.timeout_ms || 30000
      });
      
      this.logger.info('SFTP connection established', {
        host: this.config.sftp.host,
        port: this.config.sftp.port
      });
      
      return sftp;
    } catch (error) {
      this.logger.error('Failed to connect to SFTP', {
        error: error.message,
        host: this.config.sftp.host
      });
      throw error;
    }
  }
  
  /**
   * Release connection back to pool
   */
  releaseConnection(sftp) {
    if (this.connectionPool.length < this.maxConnections) {
      this.connectionPool.push(sftp);
    } else {
      sftp.end().catch(err => {
        this.logger.warn('Error closing SFTP connection', { error: err.message });
      });
    }
  }
  
  /**
   * List files in a directory
   */
  async listFiles(dirPath) {
    const sftp = await this.getConnection();
    
    try {
      // Default to root directory if path is empty
      const targetPath = dirPath || '/';
      
      this.logger.info('Listing SFTP directory', { path: targetPath });
      
      const files = await sftp.list(targetPath);
      
      // Transform to match expected format
      const result = files.map(file => ({
        name: file.name,
        type: file.type === 'd' ? 'folder' : 'file',
        size: file.size,
        modifyTime: file.modifyTime
      }));
      
      this.logger.info('SFTP directory listed successfully', {
        path: targetPath,
        count: result.length
      });
      
      return result;
    } catch (error) {
      this.logger.error('Failed to list SFTP directory', {
        path: dirPath,
        error: error.message
      });
      throw error;
    } finally {
      this.releaseConnection(sftp);
    }
  }
  
  /**
   * Download file and stream to response
   */
  async downloadFile(dirPath, fileName, responseStream) {
    const sftp = await this.getConnection();
    
    try {
      const filePath = path.posix.join(dirPath || '/', fileName);
      
      this.logger.info('Downloading SFTP file', { 
        path: filePath,
        fileName 
      });
      
      // Use fastGet for streaming with pipe
      const stream = sftp.createReadStream(filePath);
      
      return new Promise((resolve, reject) => {
        stream.pipe(responseStream);
        
        stream.on('end', () => {
          this.logger.info('SFTP file download completed', { fileName });
          resolve();
        });
        
        stream.on('error', (error) => {
          this.logger.error('SFTP stream error', { 
            fileName, 
            error: error.message 
          });
          reject(error);
        });
        
        responseStream.on('error', (error) => {
          this.logger.error('Response stream error', { 
            fileName, 
            error: error.message 
          });
          stream.destroy();
          reject(error);
        });
      });
    } catch (error) {
      this.logger.error('Failed to download SFTP file', {
        path: dirPath,
        fileName,
        error: error.message
      });
      throw error;
    } finally {
      this.releaseConnection(sftp);
    }
  }
  
  /**
   * Close all connections
   */
  async closeAll() {
    const closePromises = this.connectionPool.map(sftp => 
      sftp.end().catch(err => 
        this.logger.warn('Error closing SFTP connection', { error: err.message })
      )
    );
    
    await Promise.all(closePromises);
    this.connectionPool = [];
  }
}

export default SFTPRepository;
