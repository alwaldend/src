"""Train, evaluate, and save a fare predictor from the course taxi dataset."""

import argparse
import logging
import math
import pathlib

import joblib
import numpy
import numpy.typing
import pandas
import sklearn.ensemble
import sklearn.metrics
import sklearn.model_selection

from src.service import schemas

_LOGGER: logging.Logger = logging.getLogger(__name__)
"""Logger for held-out evaluation results."""


def preprocess_data(data: pandas.DataFrame) -> pandas.DataFrame:
    """Filter invalid trips and derive distance without changing the input."""
    valid: pandas.DataFrame = _valid_trips(data).copy()
    valid["distance"] = numpy.sqrt(
        (valid["dropoff_longitude"] - valid["pickup_longitude"]) ** 2
        + (valid["dropoff_latitude"] - valid["pickup_latitude"]) ** 2
    )
    return valid[["distance", "passenger_count"]]


def _valid_trips(data: pandas.DataFrame) -> pandas.DataFrame:
    """Select trips with a positive fare and one to six passengers."""
    return data.loc[
        (data["fare_amount"] > 0)
        & (data["passenger_count"] > 0)
        & (data["passenger_count"] <= 6)
    ]


def train(dataset: pathlib.Path, output: pathlib.Path) -> None:
    """Fit on training rows, log held-out metrics, and save the predictor."""
    data: pandas.DataFrame = _valid_trips(pandas.read_csv(dataset))
    if len(data) < 3:
        raise ValueError(
            "Need at least three valid trips to train and evaluate"
        )

    features: numpy.typing.NDArray[numpy.float64] = data.loc[
        :, list(schemas.FARE_FEATURES)
    ].to_numpy(dtype=numpy.float64)
    fares: numpy.typing.NDArray[numpy.float64] = data["fare_amount"].to_numpy(
        dtype=numpy.float64
    )
    train_features: numpy.typing.NDArray[numpy.float64]
    test_features: numpy.typing.NDArray[numpy.float64]
    train_fares: numpy.typing.NDArray[numpy.float64]
    test_fares: numpy.typing.NDArray[numpy.float64]
    train_features, test_features, train_fares, test_fares = (
        sklearn.model_selection.train_test_split(
            features,
            fares,
            test_size=max(2, math.ceil(len(data) * 0.2)),
            random_state=0,
        )
    )

    model: sklearn.ensemble.HistGradientBoostingRegressor = (
        sklearn.ensemble.HistGradientBoostingRegressor(random_state=0)
    )
    model.fit(train_features, train_fares)
    predictions: numpy.typing.NDArray[numpy.float64] = model.predict(
        test_features
    )
    _LOGGER.info(
        "Held-out metrics (train=%d, test=%d): RMSE=%.3f MAE=%.3f R²=%.3f",
        len(train_fares),
        len(test_fares),
        sklearn.metrics.root_mean_squared_error(test_fares, predictions),
        sklearn.metrics.mean_absolute_error(test_fares, predictions),
        sklearn.metrics.r2_score(test_fares, predictions),
    )
    joblib.dump(model, output)


def main() -> None:
    """Train a fare predictor from the paths passed on the command line."""
    parser: argparse.ArgumentParser = argparse.ArgumentParser(
        description=__doc__
    )
    parser.add_argument("--dataset", type=pathlib.Path, required=True)
    parser.add_argument("--output", type=pathlib.Path, required=True)
    arguments: argparse.Namespace = parser.parse_args()
    logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
    train(arguments.dataset, arguments.output)


if __name__ == "__main__":
    main()
