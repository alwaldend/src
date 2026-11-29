"""Access the dataset and commit-specific model for Module 3 CI."""

import os
import re
import typing

import boto3
import botocore.config


class StorageClient(typing.Protocol):
    """S3 operations used by the train and deploy jobs."""

    def download_file(self, bucket: str, key: str, path: str, /) -> None:
        """Download an object into a local file."""
        ...

    def put_object(
        self, *, Bucket: str, Key: str, Body: typing.BinaryIO, IfNoneMatch: str
    ) -> object:
        """Create an object subject to its existence precondition."""
        ...

    def generate_presigned_url(
        self, *, ClientMethod: str, Params: dict[str, str], ExpiresIn: int
    ) -> str:
        """Sign a time-limited request for an S3 object."""
        ...


def client() -> StorageClient:
    """Configure boto3 for the pipeline's S3 endpoint and region."""
    return boto3.client(
        "s3",
        endpoint_url=os.environ["AWS_ENDPOINT_URL"],
        region_name=os.environ["AWS_DEFAULT_REGION"],
        config=botocore.config.Config(signature_version="s3v4"),
    )


def model_key() -> str:
    """Return the key shared by all pipelines building this commit."""
    commit: str = os.environ["CI_COMMIT_SHA"]
    if re.fullmatch(r"[0-9a-f]{40}", commit) is None:
        raise ValueError("CI_COMMIT_SHA must be a full Git commit SHA")
    return f"module_3/models/{commit}/model.pkl"
