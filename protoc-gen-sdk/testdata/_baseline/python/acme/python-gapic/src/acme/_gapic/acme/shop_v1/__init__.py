# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme._gapic.acme.shop_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme._gapic.acme.shop_v1.services.shelf_service",
"acme._gapic.acme.shop_v1.types.errors",
"acme._gapic.acme.shop_v1.types.shop",
}


from .services.shelf_service import ShelfServiceClient
from .services.shelf_service import ShelfServiceAsyncClient

from .types.errors import ErrorReason
from .types.shop import Book
from .types.shop import CreateBookRequest
from .types.shop import CreateShelfRequest
from .types.shop import DeleteShelfRequest
from .types.shop import GetBookRequest
from .types.shop import GetShelfRequest
from .types.shop import Label
from .types.shop import LendBookRequest
from .types.shop import ListBooksRequest
from .types.shop import ListBooksResponse
from .types.shop import ListShelvesRequest
from .types.shop import ListShelvesResponse
from .types.shop import Shelf
from .types.shop import UpdateShelfRequest

__all__ = (
    'ShelfServiceAsyncClient',
'Book',
'CreateBookRequest',
'CreateShelfRequest',
'DeleteShelfRequest',
'ErrorReason',
'GetBookRequest',
'GetShelfRequest',
'Label',
'LendBookRequest',
'ListBooksRequest',
'ListBooksResponse',
'ListShelvesRequest',
'ListShelvesResponse',
'Shelf',
'ShelfServiceClient',
'UpdateShelfRequest',
)

api_core.check_python_version("acme._gapic.acme.shop_v1")
api_core.check_dependency_versions("acme._gapic.acme.shop_v1")
