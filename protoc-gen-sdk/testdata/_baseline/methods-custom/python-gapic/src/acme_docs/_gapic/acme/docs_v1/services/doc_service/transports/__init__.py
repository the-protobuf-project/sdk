# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import DocServiceTransport
from .grpc import DocServiceGrpcTransport
from .grpc_asyncio import DocServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[DocServiceTransport]]
_transport_registry['grpc'] = DocServiceGrpcTransport
_transport_registry['grpc_asyncio'] = DocServiceGrpcAsyncIOTransport

__all__ = (
    'DocServiceTransport',
    'DocServiceGrpcTransport',
    'DocServiceGrpcAsyncIOTransport',
)
