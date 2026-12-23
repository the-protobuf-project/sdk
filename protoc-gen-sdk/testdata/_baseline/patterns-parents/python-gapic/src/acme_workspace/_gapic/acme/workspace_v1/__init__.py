# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_workspace._gapic.acme.workspace_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_workspace._gapic.acme.workspace_v1.services.alias_service",
"acme_workspace._gapic.acme.workspace_v1.services.document_service",
"acme_workspace._gapic.acme.workspace_v1.services.tree_service",
"acme_workspace._gapic.acme.workspace_v1.types.aliases",
"acme_workspace._gapic.acme.workspace_v1.types.documents",
"acme_workspace._gapic.acme.workspace_v1.types.tree",
}


from .services.alias_service import AliasServiceClient
from .services.alias_service import AliasServiceAsyncClient
from .services.document_service import DocumentServiceClient
from .services.document_service import DocumentServiceAsyncClient
from .services.tree_service import TreeServiceClient
from .services.tree_service import TreeServiceAsyncClient

from .types.aliases import DatasetAlias
from .types.aliases import GetDatasetAliasRequest
from .types.aliases import ListDatasetAliasesRequest
from .types.aliases import ListDatasetAliasesResponse
from .types.documents import Document
from .types.documents import Folder
from .types.documents import GetDocumentRequest
from .types.documents import GetFolderRequest
from .types.documents import ListDocumentsRequest
from .types.documents import ListDocumentsResponse
from .types.documents import ListFoldersRequest
from .types.documents import ListFoldersResponse
from .types.tree import Cluster
from .types.tree import Dataset
from .types.tree import GetClusterRequest
from .types.tree import GetDatasetRequest
from .types.tree import GetProjectRequest
from .types.tree import GetTableRequest
from .types.tree import ListClustersRequest
from .types.tree import ListClustersResponse
from .types.tree import ListDatasetsRequest
from .types.tree import ListDatasetsResponse
from .types.tree import ListProjectsRequest
from .types.tree import ListProjectsResponse
from .types.tree import ListTablesRequest
from .types.tree import ListTablesResponse
from .types.tree import Project
from .types.tree import Table

__all__ = (
    'AliasServiceAsyncClient',
    'DocumentServiceAsyncClient',
    'TreeServiceAsyncClient',
'AliasServiceClient',
'Cluster',
'Dataset',
'DatasetAlias',
'Document',
'DocumentServiceClient',
'Folder',
'GetClusterRequest',
'GetDatasetAliasRequest',
'GetDatasetRequest',
'GetDocumentRequest',
'GetFolderRequest',
'GetProjectRequest',
'GetTableRequest',
'ListClustersRequest',
'ListClustersResponse',
'ListDatasetAliasesRequest',
'ListDatasetAliasesResponse',
'ListDatasetsRequest',
'ListDatasetsResponse',
'ListDocumentsRequest',
'ListDocumentsResponse',
'ListFoldersRequest',
'ListFoldersResponse',
'ListProjectsRequest',
'ListProjectsResponse',
'ListTablesRequest',
'ListTablesResponse',
'Project',
'Table',
'TreeServiceClient',
)

api_core.check_python_version("acme_workspace._gapic.acme.workspace_v1")
api_core.check_dependency_versions("acme_workspace._gapic.acme.workspace_v1")
