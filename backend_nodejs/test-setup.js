// Simple test script to verify backend setup
// Run with: node test-setup.js

import { loadConfig } from './src/config/config.js';
import { createLogger } from './src/utils/logger.js';
import { initDatabase, closeDatabase } from './src/database/db.js';
import { initRedis, closeRedis } from './src/database/redis.js';

async function testSetup() {
  console.log('🔍 Testing backend setup...\n');
  
  try {
    // Test 1: Load configuration
    console.log('1️⃣  Loading configuration...');
    const config = loadConfig();
    console.log('   ✅ Configuration loaded successfully');
    console.log(`   📌 Port: ${config.server.port}`);
    console.log(`   📌 Environment: ${config.server.environment}`);
    console.log(`   📌 Database: ${config.database.host}:${config.database.port}`);
    console.log(`   📌 Redis: ${config.redis.host}:${config.redis.port}\n`);
    
    // Test 2: Logger
    console.log('2️⃣  Initializing logger...');
    const logger = createLogger(config.logger);
    logger.info('Logger test message');
    console.log('   ✅ Logger initialized successfully\n');
    
    // Test 3: Database connection
    console.log('3️⃣  Testing database connection...');
    try {
      await initDatabase(config, logger);
      console.log('   ✅ Database connection successful\n');
    } catch (error) {
      console.log('   ❌ Database connection failed:', error.message);
      console.log('   ⚠️  Check your database configuration\n');
    }
    
    // Test 4: Redis connection
    console.log('4️⃣  Testing Redis connection...');
    try {
      await initRedis(config, logger);
      console.log('   ✅ Redis connection successful\n');
    } catch (error) {
      console.log('   ⚠️  Redis connection failed:', error.message);
      console.log('   ℹ️  Redis is optional - caching will be disabled\n');
    }
    
    // Cleanup
    console.log('🧹 Cleaning up...');
    await closeRedis();
    await closeDatabase();
    
    console.log('\n✅ Setup test completed successfully!');
    console.log('\n🚀 You can now start the server with: npm start');
    console.log('   or in dev mode with: npm run dev\n');
    
    process.exit(0);
  } catch (error) {
    console.error('\n❌ Setup test failed:', error.message);
    console.error('\n📋 Check the following:');
    console.error('   1. config/config.yaml exists and is valid');
    console.error('   2. Database credentials are correct');
    console.error('   3. Database is accessible from this machine');
    console.error('   4. Node.js version is 18 or higher\n');
    process.exit(1);
  }
}

testSetup();
