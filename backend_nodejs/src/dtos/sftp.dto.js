import BaseValidator from './base.validator.js';

/**
 * Browse SFTP Request DTO
 */
export class BrowseSFTPRequestDTO {
  constructor(data) {
    this.path = data.path || '';
    BaseValidator.string(this.path, 'path', { maxLength: 1000 });
  }

  static fromRequest(req) {
    return new BrowseSFTPRequestDTO(req.body);
  }
}

/**
 * Download SFTP File Request DTO
 */
export class DownloadSFTPFileRequestDTO {
  constructor(data) {
    this.path = BaseValidator.required(data.path, 'path');
    this.file_name = BaseValidator.required(data.file_name, 'file_name');
    
    BaseValidator.string(this.path, 'path', { maxLength: 1000 });
    BaseValidator.string(this.file_name, 'file_name', { maxLength: 255 });
  }

  static fromRequest(req) {
    return new DownloadSFTPFileRequestDTO(req.query);
  }
}

/**
 * SFTP File Info Response DTO
 */
export class SFTPFileInfoDTO {
  constructor(data) {
    this.name = data.name || '';
    this.type = data.type || 'file';
    this.is_download = data.is_download || false;
    this.size = data.size || 0;
    this.modifyTime = data.modifyTime || null;
  }

  static fromArray(dataArray) {
    return dataArray.map(data => new SFTPFileInfoDTO(data));
  }
}

export default {
  BrowseSFTPRequestDTO,
  DownloadSFTPFileRequestDTO,
  SFTPFileInfoDTO
};
