# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import InventoryTransport
from .grpc import InventoryGrpcTransport
from .grpc_asyncio import InventoryGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[InventoryTransport]]
_transport_registry['grpc'] = InventoryGrpcTransport
_transport_registry['grpc_asyncio'] = InventoryGrpcAsyncIOTransport

__all__ = (
    'InventoryTransport',
    'InventoryGrpcTransport',
    'InventoryGrpcAsyncIOTransport',
)
