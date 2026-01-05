import { Module } from '@nestjs/common';
import { BenchmarkController } from './benchmark.controller';
import { BenchmarkService } from './benchmark.service';
import { DatabaseService } from './database.service';

@Module({
  imports: [],
  controllers: [BenchmarkController],
  providers: [BenchmarkService, DatabaseService],
})
export class AppModule { }

