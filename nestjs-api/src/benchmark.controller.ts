import { Controller, Get, Post, Body, Param, ParseIntPipe, Query } from '@nestjs/common';
import { BenchmarkService } from './benchmark.service';
import { DatabaseService } from './database.service';

@Controller()
export class BenchmarkController {
  constructor(
    private readonly benchmarkService: BenchmarkService,
    private readonly databaseService: DatabaseService,
  ) { }

  // Health check - minimal latency test
  @Get('health')
  health() {
    return { status: 'ok', timestamp: Date.now() };
  }

  // JSON serialization - return array of 100 objects
  @Get('json')
  json() {
    return this.benchmarkService.generateJsonData(100);
  }

  // JSON parsing and validation
  @Post('json')
  parseJson(@Body() data: any) {
    return this.benchmarkService.processJson(data);
  }

  // CPU-intensive: bcrypt hash
  @Get('hash/:text')
  async hash(@Param('text') text: string) {
    return this.benchmarkService.hashText(text);
  }

  // I/O simulation with delay
  @Get('io/delay/:ms')
  async ioDelay(@Param('ms', ParseIntPipe) ms: number) {
    return this.benchmarkService.simulateIo(ms);
  }

  // CPU-intensive: fibonacci calculation
  @Get('fibonacci/:n')
  fibonacci(@Param('n', ParseIntPipe) n: number) {
    return this.benchmarkService.fibonacci(n);
  }

  // Memory allocation test
  @Get('memory')
  memory() {
    return this.benchmarkService.allocateMemory();
  }

  // Get current memory usage
  @Get('stats')
  stats() {
    const memUsage = process.memoryUsage();
    return {
      rss: Math.round(memUsage.rss / 1024 / 1024),
      heapTotal: Math.round(memUsage.heapTotal / 1024 / 1024),
      heapUsed: Math.round(memUsage.heapUsed / 1024 / 1024),
      external: Math.round(memUsage.external / 1024 / 1024),
      unit: 'MB',
    };
  }

  // ============ DATABASE ENDPOINTS ============

  // DB Read: Get single user by ID
  @Get('db/user/:id')
  async dbGetUser(@Param('id', ParseIntPipe) id: number) {
    return this.databaseService.getUserById(id);
  }

  // DB Read: Get paginated users
  @Get('db/users')
  async dbGetUsers(
    @Query('limit', ParseIntPipe) limit: number = 10,
    @Query('offset', ParseIntPipe) offset: number = 0,
  ) {
    return this.databaseService.getUsers(limit, offset);
  }

  // DB Read: Search active users
  @Get('db/users/active')
  async dbGetActiveUsers() {
    return this.databaseService.searchUsers(true);
  }

  // DB Write: Insert event
  @Post('db/event')
  async dbInsertEvent(@Body() body: { eventType: string; payload: object }) {
    return this.databaseService.insertEvent(body.eventType, body.payload);
  }

  // DB Aggregation: Get stats
  @Get('db/stats')
  async dbStats() {
    return this.databaseService.getStats();
  }

  // DB Transaction: Complex operation
  @Post('db/transaction')
  async dbTransaction() {
    return this.databaseService.performTransaction();
  }
}

