# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_catalog._gapic.acme.catalog_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_catalog._gapic.acme.catalog_v1.services.catalog_service",
"acme_catalog._gapic.acme.catalog_v1.types.catalog",
}


from .services.catalog_service import CatalogServiceClient
from .services.catalog_service import CatalogServiceAsyncClient

from .types.catalog import Alert
from .types.catalog import Event
from .types.catalog import GetEventRequest
from .types.catalog import GetInvoiceRequest
from .types.catalog import GetOrderRequest
from .types.catalog import GetProductRequest
from .types.catalog import GetRateRequest
from .types.catalog import Invoice
from .types.catalog import ListEventsRequest
from .types.catalog import ListEventsResponse
from .types.catalog import ListInvoicesRequest
from .types.catalog import ListInvoicesResponse
from .types.catalog import ListOrdersRequest
from .types.catalog import ListOrdersResponse
from .types.catalog import ListProductsRequest
from .types.catalog import ListProductsResponse
from .types.catalog import ListRatesRequest
from .types.catalog import ListRatesResponse
from .types.catalog import Order
from .types.catalog import Product
from .types.catalog import Rate

__all__ = (
    'CatalogServiceAsyncClient',
'Alert',
'CatalogServiceClient',
'Event',
'GetEventRequest',
'GetInvoiceRequest',
'GetOrderRequest',
'GetProductRequest',
'GetRateRequest',
'Invoice',
'ListEventsRequest',
'ListEventsResponse',
'ListInvoicesRequest',
'ListInvoicesResponse',
'ListOrdersRequest',
'ListOrdersResponse',
'ListProductsRequest',
'ListProductsResponse',
'ListRatesRequest',
'ListRatesResponse',
'Order',
'Product',
'Rate',
)

api_core.check_python_version("acme_catalog._gapic.acme.catalog_v1")
api_core.check_dependency_versions("acme_catalog._gapic.acme.catalog_v1")
