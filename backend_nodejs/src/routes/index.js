import express from 'express';

export function createRoutes(controllers, middleware, authService) {
  const router = express.Router();
  
  // Extranet routes
  router.post('/extranet/files', 
    controllers.extranet.listFiles
  );
  
  // Download routes - support both query params and wildcard path
  router.get('/extranet/download', 
    controllers.extranet.downloadFile
  );
  
  router.get('/extranet/download/*', 
    controllers.extranet.downloadFile
  );
  
  // SFTP routes (require authentication)
  router.post('/sftp/browse', 
    middleware.auth(authService),
    controllers.sftp.browse
  );
  
  router.get('/sftp/download', 
    middleware.auth(authService),
    controllers.sftp.downloadFile
  );
  
  // BhavCopy routes (require authentication)
  router.get('/bhavcopy/process', 
    middleware.auth(authService),
    controllers.bhavcopy.process
  );
  
  router.get('/bhavcopy/fetch', 
    middleware.auth(authService),
    controllers.bhavcopy.fetch
  );
  
  // Health check
  router.get('/health', 
    controllers.health.check
  );
  
  return router;
}

export default createRoutes;
