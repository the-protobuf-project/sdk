# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import CatalogServiceTransport
from .grpc import CatalogServiceGrpcTransport
from .grpc_asyncio import CatalogServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[CatalogServiceTransport]]
_transport_registry['grpc'] = CatalogServiceGrpcTransport
_transport_registry['grpc_asyncio'] = CatalogServiceGrpcAsyncIOTransport

__all__ = (
    'CatalogServiceTransport',
    'CatalogServiceGrpcTransport',
    'CatalogServiceGrpcAsyncIOTransport',
)
