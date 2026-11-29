"""Exercise the taxi service through its HTTP routes and lifespan."""

import asyncio

import fastapi
import httpx

from src.service import main


class _FixedFare:
    """Predict a known fare for each trip in a request."""

    def __init__(self, fare: float) -> None:
        """Set the fare returned by this predictor."""
        self._fare: float = fare
        """Fare returned for each trip."""

    def predict(self, features: list[list[float]]) -> list[float]:
        """Return one fare per trip in the batch."""
        return [self._fare for _ in features]


def test_app_instances_use_their_own_models() -> None:
    """Serve predictions from the model loaded for each app instance."""
    asyncio.run(_verify_app_instances())


async def _verify_app_instances() -> None:
    """Run both app lifespans and exercise their HTTP routes."""
    first: fastapi.FastAPI = main.create_app(lambda: _FixedFare(12.34))
    second: fastapi.FastAPI = main.create_app(lambda: _FixedFare(56.75))
    request: dict[str, list[dict[str, float]]] = {
        "data": [
            {
                "pickup_latitude": 40.7,
                "pickup_longitude": -73.9,
                "dropoff_latitude": 40.8,
                "dropoff_longitude": -74.0,
                "passenger_count": 1,
            }
        ]
    }

    async with (
        first.router.lifespan_context(first),
        second.router.lifespan_context(second),
        httpx.AsyncClient(
            transport=httpx.ASGITransport(app=first),
            base_url="http://testserver",
        ) as first_client,
        httpx.AsyncClient(
            transport=httpx.ASGITransport(app=second),
            base_url="http://testserver",
        ) as second_client,
    ):
        first_prediction: httpx.Response = await first_client.post(
            "/api/predict/", json=request
        )
        second_prediction: httpx.Response = await second_client.post(
            "/api/predict/", json=request
        )
        assert first_prediction.status_code == 200
        assert second_prediction.status_code == 200
        assert first_prediction.json() == {"predictions": ["12.34 $"]}
        assert second_prediction.json() == {"predictions": ["56.75 $"]}
        assert (await first_client.get("/")).status_code == 200
        form: httpx.Response = await first_client.get("/predict/form/")
        assert 'id="predictForm"' in form.text
