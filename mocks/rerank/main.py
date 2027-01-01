"""Mock of Cohere rerank on Azure, to try the gateway's /openai/v1/rerank with no Azure deployment.

Run: pip install -r requirements.txt && python main.py
Scores are word overlap, not real relevance. The key is "mock-key".
"""

import re

import uvicorn
from fastapi import FastAPI, Header
from fastapi.responses import JSONResponse

MODELS = ("cohere-rerank-v4.0-pro", "cohere-rerank-v4.0-fast", "cohere-rerank-v5-pro", "cohere-rerank-v5-fast")
app = FastAPI()


def words(text: str) -> set[str]:
    return set(re.findall(r"\w+", text.lower()))


def fail(status: int, message: str) -> JSONResponse:
    return JSONResponse({"message": message}, status)


@app.post("/providers/cohere/v2/rerank")
def rerank(body: dict, api_key: str = Header("")):
    if api_key != "mock-key":
        return fail(401, "invalid api key")
    model, query, docs = body.get("model", ""), body.get("query"), body.get("documents")
    if model.lower() not in MODELS:
        return fail(404, f"deployment {model} not found")
    if not query or not docs:
        return fail(400, "query and documents must not be empty")
    if query == "fail":  # send this query to see how the gateway handles a provider failure
        return fail(500, "mock failure")

    wanted = words(query)
    results = [
        {"index": i, "relevance_score": round(len(wanted & words(doc)) / len(wanted or {""}), 4)}
        for i, doc in enumerate(docs)
    ]
    results.sort(key=lambda r: -r["relevance_score"])

    # v4 bills one search unit per 100 documents; v5 bills input tokens (about 4 characters each).
    if "v5" in model.lower():
        billed = {"input_tokens": (len(query) + sum(map(len, docs))) // 4}
    else:
        billed = {"search_units": (len(docs) + 99) // 100}
    return {
        "id": "mock-rerank",
        "results": results[: body.get("top_n") or len(results)],
        "meta": {"api_version": {"version": "2"}, "billed_units": billed},
    }


if __name__ == "__main__":
    uvicorn.run(app, host="127.0.0.1", port=9100)
