# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import ParcelServiceTransport
from .grpc import ParcelServiceGrpcTransport
from .grpc_asyncio import ParcelServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[ParcelServiceTransport]]
_transport_registry['grpc'] = ParcelServiceGrpcTransport
_transport_registry['grpc_asyncio'] = ParcelServiceGrpcAsyncIOTransport

__all__ = (
    'ParcelServiceTransport',
    'ParcelServiceGrpcTransport',
    'ParcelServiceGrpcAsyncIOTransport',
)
