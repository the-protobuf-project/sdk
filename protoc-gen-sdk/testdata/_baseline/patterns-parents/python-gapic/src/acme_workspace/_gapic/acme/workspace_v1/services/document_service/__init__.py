# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from .client import DocumentServiceClient
from .async_client import DocumentServiceAsyncClient

__all__ = (
    'DocumentServiceClient',
    'DocumentServiceAsyncClient',
)
