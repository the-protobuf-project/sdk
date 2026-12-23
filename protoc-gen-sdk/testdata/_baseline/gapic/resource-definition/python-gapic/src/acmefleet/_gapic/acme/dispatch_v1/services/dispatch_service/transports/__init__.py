# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import DispatchServiceTransport
from .grpc import DispatchServiceGrpcTransport
from .grpc_asyncio import DispatchServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[DispatchServiceTransport]]
_transport_registry['grpc'] = DispatchServiceGrpcTransport
_transport_registry['grpc_asyncio'] = DispatchServiceGrpcAsyncIOTransport

__all__ = (
    'DispatchServiceTransport',
    'DispatchServiceGrpcTransport',
    'DispatchServiceGrpcAsyncIOTransport',
)
