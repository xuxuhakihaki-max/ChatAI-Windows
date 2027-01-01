"""One utterance. Invoked from the embedded source in ChatAI.exe."""
import asyncio
import sys

import edge_tts
from edge_tts.network import SSL_CTX

SSL_CTX.load_default_certs()


async def read_aloud(text):
    client = edge_tts.Communicate(text, "vi-VN-HoaiMyNeural",
                                  connect_timeout=3, receive_timeout=5)
    size = 0
    async for item in client.stream():
        if item["type"] == "audio":
            size += len(item["data"])
            if size > 2 * 1024 * 1024:
                raise ValueError("Audio too large")
            sys.stdout.buffer.write(item["data"])
    if size < 128:
        raise ValueError("No audio")


if __name__ == "__main__":
    phrase = sys.stdin.buffer.read(4097).decode("utf-8").strip()
    if not 0 < len(phrase) <= 480:
        raise SystemExit(2)
    asyncio.run(read_aloud(phrase))
