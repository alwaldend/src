"""Load the serialized model used for taxi fare prediction."""

import collections.abc
import os
import pathlib
import typing

import joblib


class FareModel(typing.Protocol):
    """Interface used by the service to predict a batch of fares."""

    def predict(
        self, features: list[list[float]]
    ) -> collections.abc.Iterable[float]:
        """Return one predicted fare per input trip."""
        ...


def load_model() -> FareModel:
    """Load the model provided by the build or a local training run."""
    configured_path: str | None = os.environ.get("MODULE_3_MODEL_PATH")
    path: pathlib.Path = (
        pathlib.Path(configured_path)
        if configured_path
        else pathlib.Path(__file__).resolve().with_name("model.pkl")
    )
    if not path.is_file():
        raise FileNotFoundError(f"Module 3 model file is required at {path}")
    return typing.cast(FareModel, joblib.load(path))
