# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_orders._gapic.acme.billing_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_orders._gapic.acme.billing_v1.services.invoice_service",
"acme_orders._gapic.acme.billing_v1.types.billing",
}


from .services.invoice_service import InvoiceServiceClient
from .services.invoice_service import InvoiceServiceAsyncClient

from .types.billing import CreateInvoiceRequest
from .types.billing import GetInvoiceRequest
from .types.billing import Invoice
from .types.billing import ListInvoicesRequest
from .types.billing import ListInvoicesResponse
from .types.billing import PayInvoiceRequest

__all__ = (
    'InvoiceServiceAsyncClient',
'CreateInvoiceRequest',
'GetInvoiceRequest',
'Invoice',
'InvoiceServiceClient',
'ListInvoicesRequest',
'ListInvoicesResponse',
'PayInvoiceRequest',
)

api_core.check_python_version("acme_orders._gapic.acme.billing_v1")
api_core.check_dependency_versions("acme_orders._gapic.acme.billing_v1")
