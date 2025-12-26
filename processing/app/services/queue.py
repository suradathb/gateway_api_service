import json
import redis
from fastapi.encoders import jsonable_encoder

r = redis.Redis(host="localhost", port=6379, db=0)

def enqueue(data: dict):
    safe = jsonable_encoder(data)
    r.rpush("integration_jobs", json.dumps(safe, ensure_ascii=False))
    print("enqueue->redis:", safe)
