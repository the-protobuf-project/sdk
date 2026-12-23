# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import OrderServiceTransport
from .grpc import OrderServiceGrpcTransport
from .grpc_asyncio import OrderServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[OrderServiceTransport]]
_transport_registry['grpc'] = OrderServiceGrpcTransport
_transport_registry['grpc_asyncio'] = OrderServiceGrpcAsyncIOTransport

__all__ = (
    'OrderServiceTransport',
    'OrderServiceGrpcTransport',
    'OrderServiceGrpcAsyncIOTransport',
)
