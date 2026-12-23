# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_library._gapic.acme.library_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_library._gapic.acme.library_v1.services.library_service",
"acme_library._gapic.acme.library_v1.types.library",
}


from .services.library_service import LibraryServiceClient
from .services.library_service import LibraryServiceAsyncClient

from .types.library import Book
from .types.library import CreateBookRequest
from .types.library import GetBookRequest
from .types.library import ListBooksRequest
from .types.library import ListBooksResponse
from .types.library import Binding

__all__ = (
    'LibraryServiceAsyncClient',
'Binding',
'Book',
'CreateBookRequest',
'GetBookRequest',
'LibraryServiceClient',
'ListBooksRequest',
'ListBooksResponse',
)

api_core.check_python_version("acme_library._gapic.acme.library_v1")
api_core.check_dependency_versions("acme_library._gapic.acme.library_v1")
