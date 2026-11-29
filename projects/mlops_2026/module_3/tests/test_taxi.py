"""Verify preprocessing of the course taxi fare dataset."""

import pandas
import pytest

from src.service import train_and_save_model


def test_preprocess_data_does_not_modify_original_dataframe() -> None:
    """Keep the caller's data and columns intact."""
    original: pandas.DataFrame = pandas.DataFrame(
        {
            "fare_amount": [10.0],
            "passenger_count": [1],
            "pickup_longitude": [-73.9],
            "pickup_latitude": [40.7],
            "dropoff_longitude": [-74.0],
            "dropoff_latitude": [40.8],
        }
    )
    snapshot: pandas.DataFrame = original.copy()

    train_and_save_model.preprocess_data(original)

    pandas.testing.assert_frame_equal(original, snapshot)


@pytest.fixture
def raw_uber_data() -> pandas.DataFrame:
    """Provide valid trips and trips with invalid fares or passenger counts."""
    return pandas.DataFrame(
        {
            "fare_amount": [10.0, -5.0, 20.0, 15.0, 30.0],
            "pickup_longitude": [-73.9] * 5,
            "pickup_latitude": [40.7] * 5,
            "dropoff_longitude": [-74.0] * 5,
            "dropoff_latitude": [40.8] * 5,
            "passenger_count": [1, 2, 0, 7, 3],
        }
    )


def test_filters_invalid_rows(raw_uber_data: pandas.DataFrame) -> None:
    """Discard trips with invalid fares or passenger counts."""
    processed: pandas.DataFrame = train_and_save_model.preprocess_data(
        raw_uber_data
    )
    assert list(processed["passenger_count"]) == [1, 3]


def test_creates_distance_feature() -> None:
    """Calculate the distance from the pickup and drop-off coordinates."""
    data: pandas.DataFrame = pandas.DataFrame(
        {
            "fare_amount": [10.0],
            "passenger_count": [1],
            "pickup_longitude": [0.0],
            "pickup_latitude": [0.0],
            "dropoff_longitude": [3.0],
            "dropoff_latitude": [4.0],
        }
    )
    processed: pandas.DataFrame = train_and_save_model.preprocess_data(data)
    assert processed["distance"].iloc[0] == pytest.approx(5.0)


def test_returns_correct_columns(raw_uber_data: pandas.DataFrame) -> None:
    """Return distance and passenger count in feature order."""
    processed: pandas.DataFrame = train_and_save_model.preprocess_data(
        raw_uber_data
    )
    assert list(processed.columns) == ["distance", "passenger_count"]


@pytest.mark.parametrize(
    "test_input, expected_rows",
    [
        ({"passenger_count": [0], "fare_amount": [10]}, 0),
        ({"passenger_count": [7], "fare_amount": [10]}, 0),
        ({"passenger_count": [1], "fare_amount": [-10]}, 0),
        ({"passenger_count": [1, 2], "fare_amount": [10, 20]}, 2),
    ],
)
def test_edge_case_filtering(
    test_input: dict[str, list[int]], expected_rows: int
) -> None:
    """Check the number of retained trips across filtering boundaries."""
    count: int = len(test_input["passenger_count"])
    data: pandas.DataFrame = pandas.DataFrame(
        {
            "pickup_longitude": [-73.9] * count,
            "pickup_latitude": [40.7] * count,
            "dropoff_longitude": [-74.0] * count,
            "dropoff_latitude": [40.8] * count,
            **test_input,
        }
    )
    processed: pandas.DataFrame = train_and_save_model.preprocess_data(data)
    assert len(processed) == expected_rows
