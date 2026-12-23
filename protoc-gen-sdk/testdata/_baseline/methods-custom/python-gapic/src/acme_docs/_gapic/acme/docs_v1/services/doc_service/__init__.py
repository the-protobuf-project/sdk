# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from .client import DocServiceClient
from .async_client import DocServiceAsyncClient

__all__ = (
    'DocServiceClient',
    'DocServiceAsyncClient',
)
