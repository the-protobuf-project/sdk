# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_orders._gapic.acme.orders_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_orders._gapic.acme.orders_v1.services.order_service",
"acme_orders._gapic.acme.orders_v1.types.orders",
}


from .services.order_service import OrderServiceClient
from .services.order_service import OrderServiceAsyncClient

from .types.orders import CreateOrderRequest
from .types.orders import GetOrderRequest
from .types.orders import ListOrdersRequest
from .types.orders import ListOrdersResponse
from .types.orders import Order

__all__ = (
    'OrderServiceAsyncClient',
'CreateOrderRequest',
'GetOrderRequest',
'ListOrdersRequest',
'ListOrdersResponse',
'Order',
'OrderServiceClient',
)

api_core.check_python_version("acme_orders._gapic.acme.orders_v1")
api_core.check_dependency_versions("acme_orders._gapic.acme.orders_v1")
