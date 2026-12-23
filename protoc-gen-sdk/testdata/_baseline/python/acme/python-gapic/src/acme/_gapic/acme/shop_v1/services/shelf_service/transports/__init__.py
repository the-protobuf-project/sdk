# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import ShelfServiceTransport
from .grpc import ShelfServiceGrpcTransport
from .grpc_asyncio import ShelfServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[ShelfServiceTransport]]
_transport_registry['grpc'] = ShelfServiceGrpcTransport
_transport_registry['grpc_asyncio'] = ShelfServiceGrpcAsyncIOTransport

__all__ = (
    'ShelfServiceTransport',
    'ShelfServiceGrpcTransport',
    'ShelfServiceGrpcAsyncIOTransport',
)
