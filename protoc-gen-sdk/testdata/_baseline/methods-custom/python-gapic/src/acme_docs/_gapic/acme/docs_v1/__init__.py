# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_docs._gapic.acme.docs_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_docs._gapic.acme.docs_v1.services.doc_service",
"acme_docs._gapic.acme.docs_v1.types.docs",
}


from .services.doc_service import DocServiceClient
from .services.doc_service import DocServiceAsyncClient

from .types.docs import ArchiveDocRequest
from .types.docs import Doc
from .types.docs import DuplicateDocRequest
from .types.docs import ExportDocRequest
from .types.docs import ExportDocResponse
from .types.docs import Folder
from .types.docs import GetDocRequest
from .types.docs import GetFolderRequest
from .types.docs import ImportDocsRequest
from .types.docs import ImportDocsResponse
from .types.docs import ListDocsRequest
from .types.docs import ListDocsResponse
from .types.docs import ListFoldersRequest
from .types.docs import ListFoldersResponse
from .types.docs import NormalizeTextRequest
from .types.docs import NormalizeTextResponse

__all__ = (
    'DocServiceAsyncClient',
'ArchiveDocRequest',
'Doc',
'DocServiceClient',
'DuplicateDocRequest',
'ExportDocRequest',
'ExportDocResponse',
'Folder',
'GetDocRequest',
'GetFolderRequest',
'ImportDocsRequest',
'ImportDocsResponse',
'ListDocsRequest',
'ListDocsResponse',
'ListFoldersRequest',
'ListFoldersResponse',
'NormalizeTextRequest',
'NormalizeTextResponse',
)

api_core.check_python_version("acme_docs._gapic.acme.docs_v1")
api_core.check_dependency_versions("acme_docs._gapic.acme.docs_v1")
