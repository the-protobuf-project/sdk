# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import NoteServiceTransport
from .grpc import NoteServiceGrpcTransport
from .grpc_asyncio import NoteServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[NoteServiceTransport]]
_transport_registry['grpc'] = NoteServiceGrpcTransport
_transport_registry['grpc_asyncio'] = NoteServiceGrpcAsyncIOTransport

__all__ = (
    'NoteServiceTransport',
    'NoteServiceGrpcTransport',
    'NoteServiceGrpcAsyncIOTransport',
)
