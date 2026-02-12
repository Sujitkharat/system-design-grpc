import redis
import psycopg2
import json
import time

r = redis.Redis(host="redis", port=6379, decode_responses=True)

conn = None
while conn is None:
    try:
        conn = psycopg2.connect(
            host="postgres",
            database="appdb",
            user="appuser",
            password="apppass",
        )
    except Exception:
        print("Waiting for DB...")
        time.sleep(2)

cur = conn.cursor()

cur.execute("""
CREATE TABLE IF NOT EXISTS notifications (
    id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL,
    order_id UUID NOT NULL,
    message TEXT NOT NULL,
    sent_at TIMESTAMP DEFAULT NOW()
)
""")
conn.commit()

print("Notification worker started...")

while True:
    _, data = r.brpop("order_events")

    event = json.loads(data)

    message = f"Order {event['order_id']} created!"

    cur.execute(
        "INSERT INTO notifications (user_id, order_id, message) VALUES (%s, %s, %s)",
        (event["user_id"], event["order_id"], message),
    )
    conn.commit()

    print("Notification stored:", message)