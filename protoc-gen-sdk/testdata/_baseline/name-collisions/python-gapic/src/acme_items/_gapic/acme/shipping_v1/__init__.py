# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_items._gapic.acme.shipping_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_items._gapic.acme.shipping_v1.services.item_service",
"acme_items._gapic.acme.shipping_v1.types.shipping",
}


from .services.item_service import ItemServiceClient
from .services.item_service import ItemServiceAsyncClient

from .types.shipping import CreateItemRequest
from .types.shipping import GetItemRequest
from .types.shipping import Item
from .types.shipping import Label
from .types.shipping import ListItemsRequest
from .types.shipping import ListItemsResponse
from .types.shipping import Tier

__all__ = (
    'ItemServiceAsyncClient',
'CreateItemRequest',
'GetItemRequest',
'Item',
'ItemServiceClient',
'Label',
'ListItemsRequest',
'ListItemsResponse',
'Tier',
)

api_core.check_python_version("acme_items._gapic.acme.shipping_v1")
api_core.check_dependency_versions("acme_items._gapic.acme.shipping_v1")
