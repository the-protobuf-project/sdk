# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import TreeServiceTransport
from .grpc import TreeServiceGrpcTransport
from .grpc_asyncio import TreeServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[TreeServiceTransport]]
_transport_registry['grpc'] = TreeServiceGrpcTransport
_transport_registry['grpc_asyncio'] = TreeServiceGrpcAsyncIOTransport

__all__ = (
    'TreeServiceTransport',
    'TreeServiceGrpcTransport',
    'TreeServiceGrpcAsyncIOTransport',
)
