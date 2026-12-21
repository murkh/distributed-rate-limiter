local limit     = tonumber(ARGV[1])
local windowUs  = tonumber(ARGV[2])
local requestId = ARGV[3]
local redisTime = redis.call('TIME')
local nowUs     = redisTime[1] * 1000000 + redisTime[2]

local oldestAllowedUs = nowUs - windowUs
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', oldestAllowedUs)

local requestsInWindow = redis.call('ZCARD', KEYS[1])
if requestsInWindow >= limit then
  return 0
end

redis.call('ZADD', KEYS[1], nowUs, requestId)
redis.call('PEXPIRE', KEYS[1], math.ceil(windowUs / 1000) + 1000)
return 1
