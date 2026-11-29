"""Assemble the taxi fare prediction API and own its model lifecycle."""

import collections.abc
import logging
import pathlib
import types
import typing

import fastapi
import fastapi.responses

from src.service import predictor, schemas


class TaxiApplication:
    """Own one FastAPI application and its prediction model."""

    def __init__(
        self, load_model: collections.abc.Callable[[], predictor.FareModel]
    ) -> None:
        """Register the routes and set up model loading for startup."""
        self._load_model: collections.abc.Callable[[], predictor.FareModel] = (
            load_model
        )
        """Factory for the model loaded during each lifespan."""
        self._model: predictor.FareModel | None = None
        """Model available while the application is running."""
        self._app: fastapi.FastAPI = fastapi.FastAPI(
            title="Uber Price Predictor API",
            description=(
                "Предскажи цену поездки в Uber "
                "на основе градиентного бустинга."
            ),
            version="1.0.0",
            contact={"name": "Your Name", "email": "your_email@example.com"},
            lifespan=self,
        )
        """ASGI application served by Gunicorn."""
        self._app.add_api_route(
            "/",
            self._read_root,
            methods=["GET"],
            name="read_root",
            tags=["Health Check"],
        )
        self._app.add_api_route(
            "/api/predict/",
            self._predict,
            methods=["POST"],
            name="predict",
            response_model=schemas.PredictionResponse,
            tags=["Predictions"],
        )
        self._app.add_api_route(
            "/predict/form/",
            self._get_form,
            methods=["GET"],
            name="get_form",
            response_class=fastapi.responses.HTMLResponse,
            tags=["UI"],
        )

    @property
    def app(self) -> fastapi.FastAPI:
        """Return the configured ASGI application."""
        return self._app

    def __call__(self, _app: fastapi.FastAPI) -> typing.Self:
        """Return the async context manager for FastAPI's lifespan hook."""
        return self

    async def __aenter__(self) -> None:
        """Load the predictor before the application starts serving."""
        self._model = self._load_model()

    async def __aexit__(
        self,
        _exc_type: type[BaseException] | None,
        _exc: BaseException | None,
        _traceback: types.TracebackType | None,
    ) -> None:
        """Release the predictor when the application shuts down."""
        self._model = None

    def _read_root(self) -> dict[str, str]:
        """Report that the predictor is running."""
        return {"message": "Uber Price Predictor is running!"}

    def _predict(
        self, request: schemas.BatchPredictionRequest
    ) -> schemas.PredictionResponse:
        """Predict a fare for each trip in the request."""
        model: predictor.FareModel | None = self._model
        if model is None:
            raise fastapi.HTTPException(
                status_code=503, detail="Prediction model is unavailable"
            )
        features: list[list[float]] = [
            [
                typing.cast(float, getattr(trip, column))
                for column in schemas.FARE_FEATURES
            ]
            for trip in request.data
        ]
        try:
            return schemas.PredictionResponse(
                predictions=[
                    f"{fare:.2f} $" for fare in model.predict(features)
                ]
            )
        except Exception as error:
            logging.getLogger(__name__).exception("Fare prediction failed")
            raise fastapi.HTTPException(
                status_code=500, detail="Ошибка предсказания"
            ) from error

    def _get_form(self) -> fastapi.responses.HTMLResponse:
        """Serve the form for submitting trip details."""
        path: pathlib.Path = pathlib.Path(__file__).with_name(
            "prediction_form.html"
        )
        return fastapi.responses.HTMLResponse(path.read_text(encoding="utf-8"))
