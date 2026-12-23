# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import LibraryServiceTransport
from .grpc import LibraryServiceGrpcTransport
from .grpc_asyncio import LibraryServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[LibraryServiceTransport]]
_transport_registry['grpc'] = LibraryServiceGrpcTransport
_transport_registry['grpc_asyncio'] = LibraryServiceGrpcAsyncIOTransport

__all__ = (
    'LibraryServiceTransport',
    'LibraryServiceGrpcTransport',
    'LibraryServiceGrpcAsyncIOTransport',
)
