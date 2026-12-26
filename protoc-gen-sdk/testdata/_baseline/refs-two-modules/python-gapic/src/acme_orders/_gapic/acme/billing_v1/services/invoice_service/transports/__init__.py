# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import InvoiceServiceTransport
from .grpc import InvoiceServiceGrpcTransport
from .grpc_asyncio import InvoiceServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[InvoiceServiceTransport]]
_transport_registry['grpc'] = InvoiceServiceGrpcTransport
_transport_registry['grpc_asyncio'] = InvoiceServiceGrpcAsyncIOTransport

__all__ = (
    'InvoiceServiceTransport',
    'InvoiceServiceGrpcTransport',
    'InvoiceServiceGrpcAsyncIOTransport',
)
