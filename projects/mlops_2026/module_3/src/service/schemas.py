"""Request and response types for the taxi fare prediction endpoint."""

import pydantic

FARE_FEATURES: tuple[str, ...] = (
    "pickup_latitude",
    "pickup_longitude",
    "dropoff_latitude",
    "dropoff_longitude",
    "passenger_count",
)
"""Input columns consumed by both the trainer and the fare predictor."""


class PredictionRequest(pydantic.BaseModel):
    """Trip details required to predict a fare."""

    pickup_latitude: float
    """Latitude where the trip starts."""

    pickup_longitude: float
    """Longitude where the trip starts."""

    dropoff_latitude: float
    """Latitude where the trip ends."""

    dropoff_longitude: float
    """Longitude where the trip ends."""

    passenger_count: int
    """Number of passengers on the trip."""


class BatchPredictionRequest(pydantic.BaseModel):
    """Trip details submitted together to the prediction endpoint."""

    data: list[PredictionRequest]
    """Trips in request order."""


class PredictionResponse(pydantic.BaseModel):
    """Formatted fares in the same order as the submitted trips."""

    predictions: list[str]
    """Predicted fares displayed as currency strings."""
