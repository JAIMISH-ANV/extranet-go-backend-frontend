import BaseValidator from './base.validator.js';
import { PAGINATION } from '../constants/index.js';

/**
 * List Files Request DTO
 */
export class ListFilesRequestDTO {
  constructor(data) {
    this.outer = BaseValidator.required(data.outer, 'outer');
    this.segment = BaseValidator.required(data.segment, 'segment');
    this.path = data.path || '';
    this.page = data.page ? BaseValidator.integer(data.page, 'page', { min: 1 }) : null;
    this.per_page = data.per_page ? BaseValidator.integer(data.per_page, 'per_page', { 
      min: PAGINATION.MIN_PER_PAGE, 
      max: PAGINATION.MAX_PER_PAGE 
    }) : null;

    BaseValidator.string(this.outer, 'outer', { maxLength: 100 });
    BaseValidator.string(this.segment, 'segment', { maxLength: 255 });
    BaseValidator.string(this.path, 'path', { maxLength: 1000 });
  }

  static fromRequest(req) {
    return new ListFilesRequestDTO(req.body);
  }
}

/**
 * Download File Request DTO
 */
export class DownloadFileRequestDTO {
  constructor(fileId) {
    this.fileId = BaseValidator.required(fileId, 'fileId');
    BaseValidator.string(this.fileId, 'fileId', { maxLength: 1000 });
  }

  static fromRequest(req) {
    let fileId = req.params.fileId || req.params[0];
    
    if (!fileId) {
      const path = req.query.path;
      const fileName = req.query.file_name;
      
      if (path && fileName) {
        fileId = path.endsWith('/') 
          ? path + fileName 
          : path.replace(/^\//, '') + '/' + fileName;
      }
    }
    
    // Trim leading slash
    fileId = fileId?.replace(/^\//, '');
    
    return new DownloadFileRequestDTO(fileId);
  }
}

/**
 * File Info Response DTO
 */
export class FileInfoDTO {
  constructor(data) {
    this.name = data.name || '';
    this.lastUpdated = data.lastUpdated || '';
    this.size = data.size || 0;
    this.is_download = data.is_download || false;
    this.is_folder = data.is_folder || false;
  }

  static fromArray(dataArray) {
    return dataArray.map(data => new FileInfoDTO(data));
  }
}

export default {
  ListFilesRequestDTO,
  DownloadFileRequestDTO,
  FileInfoDTO
};
