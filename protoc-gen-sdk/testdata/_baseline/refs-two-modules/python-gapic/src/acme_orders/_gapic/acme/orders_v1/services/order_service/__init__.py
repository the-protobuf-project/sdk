# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from .client import OrderServiceClient
from .async_client import OrderServiceAsyncClient

__all__ = (
    'OrderServiceClient',
    'OrderServiceAsyncClient',
)
