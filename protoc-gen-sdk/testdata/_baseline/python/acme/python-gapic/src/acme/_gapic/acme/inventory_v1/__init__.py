# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme._gapic.acme.inventory_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme._gapic.acme.inventory_v1.services.inventory",
"acme._gapic.acme.inventory_v1.types.inventory",
}


from .services.inventory import InventoryClient
from .services.inventory import InventoryAsyncClient

from .types.inventory import CountStockRequest
from .types.inventory import CountStockResponse
from .types.inventory import Label

__all__ = (
    'InventoryAsyncClient',
'CountStockRequest',
'CountStockResponse',
'InventoryClient',
'Label',
)

api_core.check_python_version("acme._gapic.acme.inventory_v1")
api_core.check_dependency_versions("acme._gapic.acme.inventory_v1")
