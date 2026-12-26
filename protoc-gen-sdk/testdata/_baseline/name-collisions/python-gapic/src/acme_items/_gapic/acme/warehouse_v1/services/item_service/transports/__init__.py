# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import ItemServiceTransport
from .grpc import ItemServiceGrpcTransport
from .grpc_asyncio import ItemServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[ItemServiceTransport]]
_transport_registry['grpc'] = ItemServiceGrpcTransport
_transport_registry['grpc_asyncio'] = ItemServiceGrpcAsyncIOTransport

__all__ = (
    'ItemServiceTransport',
    'ItemServiceGrpcTransport',
    'ItemServiceGrpcAsyncIOTransport',
)
