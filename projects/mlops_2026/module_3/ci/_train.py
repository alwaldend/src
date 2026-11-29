"""Train the Module 3 fare model from S3 and publish it back to S3."""

import hashlib
import logging
import os
import pathlib
import tempfile

import botocore.exceptions

from ci import _storage
from src.service import train_and_save_model

_LOGGER: logging.Logger = logging.getLogger(__name__)
"""Logger for model publication."""

_DATASET_KEY: str = "module_3/datasets/e09961cc317d-f2daaa1094d0/uber.csv.gz"
"""Versioned key of the compressed course dataset in the Module 3 bucket."""

_DATASET_SHA256: str = (
    "f2daaa1094d0249af2d5f60027e978369dbadfbf7738642233214abb70f01b77"
)
"""SHA-256 digest of the compressed S3 dataset."""


def run() -> None:
    """Train and publish the model for this commit."""
    bucket: str = os.environ["AWS_S3_BUCKET"]
    model_key: str = _storage.model_key()
    storage: _storage.StorageClient = _storage.client()
    with tempfile.TemporaryDirectory() as directory:
        dataset: pathlib.Path = pathlib.Path(directory) / "uber.csv.gz"
        output: pathlib.Path = pathlib.Path(directory) / "model.pkl"
        storage.download_file(bucket, _DATASET_KEY, str(dataset))
        with dataset.open("rb") as stream:
            digest: str = hashlib.file_digest(stream, "sha256").hexdigest()
        if digest != _DATASET_SHA256:
            raise ValueError("Module 3 dataset SHA-256 mismatch")
        train_and_save_model.train(dataset, output)
        with output.open("rb") as stream:
            try:
                storage.put_object(
                    Bucket=bucket, Key=model_key, Body=stream, IfNoneMatch="*"
                )
            except botocore.exceptions.ClientError as error:
                if error.response["ResponseMetadata"]["HTTPStatusCode"] != 412:
                    raise
                _LOGGER.info("Reusing the existing S3 model at %s", model_key)
                return
    _LOGGER.info("Published S3 model at %s", model_key)
