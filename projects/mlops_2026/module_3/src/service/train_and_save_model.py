"""Load the course taxi dataset, train a predictor, and save the model."""

import argparse
import pathlib

import joblib
import numpy
import pandas
import sklearn.ensemble

from src.service import schemas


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
    """Train a fare predictor from a CSV and write it to the output path."""
    data: pandas.DataFrame = _valid_trips(pandas.read_csv(dataset))
    model: sklearn.ensemble.HistGradientBoostingRegressor = (
        sklearn.ensemble.HistGradientBoostingRegressor(random_state=0)
    )
    model.fit(
        data.loc[:, list(schemas.FARE_FEATURES)].to_numpy(),
        data["fare_amount"].to_numpy(),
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
    train(arguments.dataset, arguments.output)


if __name__ == "__main__":
    main()
