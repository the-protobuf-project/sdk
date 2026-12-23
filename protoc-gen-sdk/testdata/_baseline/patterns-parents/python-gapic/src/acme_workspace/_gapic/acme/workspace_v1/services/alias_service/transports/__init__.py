# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import AliasServiceTransport
from .grpc import AliasServiceGrpcTransport
from .grpc_asyncio import AliasServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[AliasServiceTransport]]
_transport_registry['grpc'] = AliasServiceGrpcTransport
_transport_registry['grpc_asyncio'] = AliasServiceGrpcAsyncIOTransport

__all__ = (
    'AliasServiceTransport',
    'AliasServiceGrpcTransport',
    'AliasServiceGrpcAsyncIOTransport',
)
