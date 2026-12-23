# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import ReportServiceTransport
from .grpc import ReportServiceGrpcTransport
from .grpc_asyncio import ReportServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[ReportServiceTransport]]
_transport_registry['grpc'] = ReportServiceGrpcTransport
_transport_registry['grpc_asyncio'] = ReportServiceGrpcAsyncIOTransport

__all__ = (
    'ReportServiceTransport',
    'ReportServiceGrpcTransport',
    'ReportServiceGrpcAsyncIOTransport',
)
