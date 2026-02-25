import axios from 'axios';
import https from 'https';
import { getPool } from '../database/db.js';
import { getRedisClient } from '../database/redis.js';
import { ExternalAPIError } from '../utils/errors.js';
import { URL } from 'url';

export class ExtranetRepository {
  constructor(config, logger) {
    this.config = config;
    this.logger = logger;
    
    // Create HTTP client with custom settings
    this.client = axios.create({
      timeout: config.extranet.timeout_ms,
      httpsAgent: new https.Agent({
        rejectUnauthorized: false, // Skip SSL verification like Go client
        keepAlive: true,
        maxSockets: 100
      }),
      maxRedirects: 5
    });
  }
  
  /**
   * Get token from cache or database, refresh if needed
   */
  async getToken() {
    const redis = getRedisClient();
    
    // Check Redis cache first
    if (redis && redis.isOpen) {
      try {
        const token = await redis.get('extranet:token');
        if (token) {
          this.logger.info('Token found in Redis cache');
          return token;
        }
        this.logger.info('Token not in Redis cache');
      } catch (error) {
        this.logger.warn('Redis error, skipping cache', { error: error.message });
      }
    }
    
    // Check database
    try {
      const pool = getPool();
      const result = await pool.request()
        .query(`
          SELECT token FROM tbl_zInfo_Credential_extranet_token 
          WHERE Trade_Date = CAST(GETDATE() AS DATE) AND Exchange = 'NSE'
        `);
      
      if (result.recordset.length > 0 && result.recordset[0].token) {
        const dbToken = result.recordset[0].token;
        this.logger.info('Token found in database, caching it');
        
        // Cache the token
        if (redis && redis.isOpen) {
          try {
            await redis.setEx('extranet:token', 
              Math.floor(this.config.extranet.token_expiry_ms / 1000), 
              dbToken);
          } catch (error) {
            this.logger.warn('Failed to cache token in Redis', { error: error.message });
          }
        }
        
        return dbToken;
      }
      
      this.logger.info('Token not in database, will refresh');
    } catch (error) {
      this.logger.warn('Database query error', { error: error.message });
    }
    
    // Refresh token if not found
    return await this.refreshToken();
  }
  
  /**
   * Refresh token by logging into NSE API
   */
  async refreshToken() {
    this.logger.info('Refreshing token from NSE API', {
      memberCode: this.config.extranet.member_code,
      loginId: this.config.extranet.login_id,
      baseURL: this.config.extranet.base_url
    });
    
    try {
      const loginPayload = {
        memberCode: this.config.extranet.member_code,
        loginId: this.config.extranet.login_id,
        password: this.config.extranet.password
      };
      
      const loginURL = `${this.config.extranet.base_url}/login/2.0`;
      this.logger.info('Sending login request', { url: loginURL });
      
      const response = await this.client.post(loginURL, loginPayload, {
        headers: { 'Content-Type': 'application/json' }
      });
      
      this.logger.info('Login response received', { status: response.status });
      
      if (!response.data || !response.data.token) {
        this.logger.error('Login response contains empty token');
        throw new Error('Received empty token from login');
      }
      
      const newToken = response.data.token;
      this.logger.info('New token received, saving to database');
      
      // Save to database
      const pool = getPool();
      await pool.request()
        .input('token', newToken)
        .input('exchange', 'NSE')
        .query(`
          MERGE tbl_zInfo_Credential_extranet_token AS target
          USING (SELECT CAST(GETDATE() AS DATE) AS Trade_Date, @exchange AS Exchange) AS source
          ON target.Trade_Date = source.Trade_Date AND target.Exchange = source.Exchange
          WHEN MATCHED THEN 
            UPDATE SET token = @token
          WHEN NOT MATCHED THEN
            INSERT (Trade_Date, Exchange, token) 
            VALUES (source.Trade_Date, source.Exchange, @token);
        `);
      
      // Cache in Redis
      const redis = getRedisClient();
      if (redis && redis.isOpen) {
        try {
          await redis.setEx('extranet:token', 
            Math.floor(this.config.extranet.token_expiry_ms / 1000), 
            newToken);
        } catch (error) {
          this.logger.warn('Failed to cache token in Redis', { error: error.message });
        }
      }
      
      return newToken;
    } catch (error) {
      this.logger.error('Failed to refresh token', { 
        error: error.message,
        response: error.response?.data
      });
      throw new ExternalAPIError('Failed to login to NSE Extranet', error.message);
    }
  }
  
  /**
   * List files from NSE Extranet API
   * URL format: GET {baseURL}/{outer}/content/2.0?segment={segment}&folderPath={path}
   */
  async listFiles(outer, segment, path) {
    let token = await this.getToken();
    
    // Ensure outer is lowercase (as per Go implementation)
    const lowerOuter = outer.toLowerCase();
    const encodedPath = encodeURIComponent(path || '');
    const url = `${this.config.extranet.base_url}/${lowerOuter}/content/2.0?segment=${segment}&folderPath=${encodedPath}`;
    
    this.logger.info('Fetching files from NSE Extranet', { url, outer: lowerOuter, segment, path });
    
    let attempt = 0;
    let lastError;
    
    while (attempt < this.config.extranet.max_retries) {
      try {
        const response = await this.client.get(url, {
          headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
          }
        });
        
        const apiResponse = response.data;
        
        // Log truncated response for debugging
        const sample = JSON.stringify(apiResponse).substring(0, 100);
        this.logger.info('Raw API Response (truncated)', { length: JSON.stringify(apiResponse).length, sample });
        
        // Check for 803 response code in body (token refresh needed)
        if (apiResponse?.responseCode?.includes('803')) {
          this.logger.warn('Received 803 response, refreshing token');
          token = await this.refreshToken();
          attempt++;
          continue;
        }
        
        // NSE API returns { data: [...], responseCode: [...] }
        const files = apiResponse?.data || apiResponse || [];
        
        this.logger.info('Files fetched successfully', { 
          status: response.status,
          count: Array.isArray(files) ? files.length : 0
        });
        
        return Array.isArray(files) ? files : [];
      } catch (error) {
        lastError = error;
        const status = error.response?.status;
        
        this.logger.warn(`File listing attempt ${attempt + 1} failed`, {
          status,
          error: error.message
        });
        
        // Handle token refresh on 401/403/803
        if (status === 401 || status === 403 || status === 803) {
          this.logger.info('Token expired or invalid, refreshing...');
          token = await this.refreshToken();
          attempt++;
          continue;
        }
        
        // Don't retry on 404
        if (status === 404) {
          return [];
        }
        
        attempt++;
        if (attempt < this.config.extranet.max_retries) {
          const delay = this.config.extranet.retry_delay_ms * Math.pow(2, attempt - 1);
          this.logger.info(`Retrying after ${delay}ms...`);
          await new Promise(resolve => setTimeout(resolve, delay));
        }
      }
    }
    
    throw new ExternalAPIError('Failed to fetch files from NSE Extranet', lastError.message);
  }
  
  /**
   * Download file from NSE Extranet API and stream to response
   * URL format: GET {baseURL}/{outer}/file/download/2.0?segment={segment}&folderPath={folderPath}&filename={filename}
   */
  async downloadFile(fileId, responseStream) {
    let token = await this.getToken();
    
    // Parse fileId to extract outer, segment, folderPath, filename
    // Expected format: "common/CM/bhavcopy/BhavCopy_NSE_CM_0_0_0_20260223_F_0000.csv.zip"
    const parts = fileId.split('/');
    if (parts.length < 3) {
      throw new ExternalAPIError(
        `Invalid file ID format: ${fileId} (expected: outer/segment/path/filename)`,
        'INVALID_FILE_ID'
      );
    }
    
    const outer = parts[0].toLowerCase(); // e.g., "common" or "member"
    const segment = parts[1];              // e.g., "CM", "FO"
    const filename = parts[parts.length - 1]; // last part is filename
    
    // Everything between segment and filename is the folder path
    let folderPath = '';
    if (parts.length > 3) {
      folderPath = parts.slice(2, parts.length - 1).join('/') + '/';
    }
    
    const url = `${this.config.extranet.base_url}/${outer}/file/download/2.0?segment=${segment}&folderPath=${encodeURIComponent(folderPath)}&filename=${encodeURIComponent(filename)}`;
    
    this.logger.info('Downloading file from NSE Extranet', {
      url,
      fileId,
      outer,
      segment,
      folderPath,
      filename
    });
    
    let attempt = 0;
    let lastError;
    
    while (attempt < this.config.extranet.max_retries) {
      try {
        const response = await this.client.get(url, {
          headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
          },
          responseType: 'stream',
          timeout: 600000, // 10 min timeout for download requests
          maxContentLength: Infinity,
          maxBodyLength: Infinity
        });
        
        // Guard: check if NSE API returned JSON error instead of file data
        const contentType = response.headers['content-type'] || '';
        if (contentType.includes('application/json')) {
          // Read JSON body to check for error
          const chunks = [];
          for await (const chunk of response.data) {
            chunks.push(chunk);
          }
          const body = Buffer.concat(chunks).toString('utf8');
          let parsed;
          try {
            parsed = JSON.parse(body);
          } catch {
            // Not valid JSON, treat as file data (shouldn't happen)
            throw new ExternalAPIError('Unexpected JSON content-type with non-JSON body');
          }
          
          // Check for 803 token refresh code
          if (parsed?.responseCode?.includes('803')) {
            this.logger.warn('Received 803 in download response, refreshing token');
            token = await this.refreshToken();
            attempt++;
            continue;
          }
          
          throw new ExternalAPIError(
            `NSE API returned error during download: ${JSON.stringify(parsed)}`,
            'DOWNLOAD_API_ERROR'
          );
        }
        
        this.logger.info('File download started', { 
          status: response.status,
          fileId,
          contentType,
          contentLength: response.headers['content-length']
        });
        
        // Pipe the response stream to the output stream with proper cleanup
        return new Promise((resolve, reject) => {
          let settled = false;
          const settle = (fn, val) => {
            if (!settled) {
              settled = true;
              fn(val);
            }
          };
          
          response.data.pipe(responseStream);
          
          response.data.on('end', () => {
            this.logger.info('File download completed', { fileId });
            settle(resolve);
          });
          
          response.data.on('error', (error) => {
            this.logger.error('Readable stream error during download', { fileId, error: error.message });
            responseStream.destroy();
            settle(reject, error);
          });
          
          responseStream.on('error', (error) => {
            this.logger.error('Writable stream error during download', { fileId, error: error.message });
            response.data.destroy();
            settle(reject, error);
          });
          
          // Clean up if client disconnects
          responseStream.on('close', () => {
            if (!response.data.destroyed) {
              response.data.destroy();
            }
            settle(resolve);
          });
        });
      } catch (error) {
        lastError = error;
        const status = error.response?.status;
        
        this.logger.warn(`File download attempt ${attempt + 1} failed`, {
          fileId,
          status,
          error: error.message
        });
        
        // Handle token refresh on 401/403/803
        if (status === 401 || status === 403 || status === 803) {
          this.logger.info('Token expired or invalid, refreshing...');
          token = await this.refreshToken();
          attempt++;
          continue;
        }
        
        attempt++;
        if (attempt < this.config.extranet.max_retries) {
          const delay = this.config.extranet.retry_delay_ms * Math.pow(2, attempt - 1);
          this.logger.info(`Retrying after ${delay}ms...`);
          await new Promise(resolve => setTimeout(resolve, delay));
          continue;
        }
        
        throw error;
      }
    }
    
    throw new ExternalAPIError('Failed to download file from NSE Extranet', lastError?.message);
  }
}

export default ExtranetRepository;
