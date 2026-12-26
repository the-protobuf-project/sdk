# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import TagServiceTransport
from .grpc import TagServiceGrpcTransport
from .grpc_asyncio import TagServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[TagServiceTransport]]
_transport_registry['grpc'] = TagServiceGrpcTransport
_transport_registry['grpc_asyncio'] = TagServiceGrpcAsyncIOTransport

__all__ = (
    'TagServiceTransport',
    'TagServiceGrpcTransport',
    'TagServiceGrpcAsyncIOTransport',
)
