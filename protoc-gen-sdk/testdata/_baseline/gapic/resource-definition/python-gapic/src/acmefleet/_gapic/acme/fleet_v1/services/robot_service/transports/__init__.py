# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from collections import OrderedDict
from typing import Dict, Type

from .base import RobotServiceTransport
from .grpc import RobotServiceGrpcTransport
from .grpc_asyncio import RobotServiceGrpcAsyncIOTransport


# Compile a registry of transports.
_transport_registry = OrderedDict()  # type: Dict[str, Type[RobotServiceTransport]]
_transport_registry['grpc'] = RobotServiceGrpcTransport
_transport_registry['grpc_asyncio'] = RobotServiceGrpcAsyncIOTransport

__all__ = (
    'RobotServiceTransport',
    'RobotServiceGrpcTransport',
    'RobotServiceGrpcAsyncIOTransport',
)
