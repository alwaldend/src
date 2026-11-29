"""Fetch the pinned course dataset and train the CI model artifact."""

import hashlib
import os
import pathlib
import tempfile

import boto3

from src.service import train_and_save_model

_DATASET_KEY: str = "module_3/datasets/e09961cc317d-f2daaa1094d0/uber.csv.gz"
"""Versioned key of the compressed course dataset in the Module 3 bucket."""

_DATASET_SHA256: str = (
    "f2daaa1094d0249af2d5f60027e978369dbadfbf7738642233214abb70f01b77"
)
"""SHA-256 digest of the compressed S3 dataset."""


def run() -> None:
    """Train from the verified S3 dataset and save the job artifact."""
    output: pathlib.Path = pathlib.Path("out/model.pkl")
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as directory:
        dataset: pathlib.Path = pathlib.Path(directory) / "uber.csv.gz"
        boto3.client(
            "s3",
            endpoint_url=os.environ["AWS_ENDPOINT_URL"],
            region_name=os.environ["AWS_DEFAULT_REGION"],
        ).download_file(
            os.environ["AWS_S3_BUCKET"], _DATASET_KEY, str(dataset)
        )
        with dataset.open("rb") as stream:
            digest: str = hashlib.file_digest(stream, "sha256").hexdigest()
        if digest != _DATASET_SHA256:
            raise ValueError("Module 3 dataset SHA-256 mismatch")
        train_and_save_model.train(dataset, output)
