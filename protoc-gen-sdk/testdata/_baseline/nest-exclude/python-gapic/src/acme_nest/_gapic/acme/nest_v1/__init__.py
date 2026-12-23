# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_nest._gapic.acme.nest_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_nest._gapic.acme.nest_v1.services.catalog_service",
"acme_nest._gapic.acme.nest_v1.services.report_service",
"acme_nest._gapic.acme.nest_v1.types.catalog",
"acme_nest._gapic.acme.nest_v1.types.reports",
}


from .services.catalog_service import CatalogServiceClient
from .services.catalog_service import CatalogServiceAsyncClient
from .services.report_service import ReportServiceClient
from .services.report_service import ReportServiceAsyncClient

from .types.catalog import ArchiveItemRequest
from .types.catalog import DeleteItemRequest
from .types.catalog import GetItemRequest
from .types.catalog import Item
from .types.catalog import ListItemsRequest
from .types.catalog import ListItemsResponse
from .types.catalog import PreviewItemRequest
from .types.catalog import PreviewItemResponse
from .types.reports import GetReportRequest
from .types.reports import ListReportsRequest
from .types.reports import ListReportsResponse
from .types.reports import PruneReportsRequest
from .types.reports import PruneReportsResponse
from .types.reports import Report

__all__ = (
    'CatalogServiceAsyncClient',
    'ReportServiceAsyncClient',
'ArchiveItemRequest',
'CatalogServiceClient',
'DeleteItemRequest',
'GetItemRequest',
'GetReportRequest',
'Item',
'ListItemsRequest',
'ListItemsResponse',
'ListReportsRequest',
'ListReportsResponse',
'PreviewItemRequest',
'PreviewItemResponse',
'PruneReportsRequest',
'PruneReportsResponse',
'Report',
'ReportServiceClient',
)

api_core.check_python_version("acme_nest._gapic.acme.nest_v1")
api_core.check_dependency_versions("acme_nest._gapic.acme.nest_v1")
