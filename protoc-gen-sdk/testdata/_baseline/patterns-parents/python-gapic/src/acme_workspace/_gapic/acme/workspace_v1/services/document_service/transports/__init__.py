# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import DocumentServiceTransport
from .grpc import DocumentServiceGrpcTransport
from .grpc_asyncio import DocumentServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[DocumentServiceTransport]]
_transport_registry['grpc'] = DocumentServiceGrpcTransport
_transport_registry['grpc_asyncio'] = DocumentServiceGrpcAsyncIOTransport

__all__ = (
    'DocumentServiceTransport',
    'DocumentServiceGrpcTransport',
    'DocumentServiceGrpcAsyncIOTransport',
)
