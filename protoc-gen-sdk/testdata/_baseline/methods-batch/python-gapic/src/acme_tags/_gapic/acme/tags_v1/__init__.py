# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_tags._gapic.acme.tags_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_tags._gapic.acme.tags_v1.services.tag_service",
"acme_tags._gapic.acme.tags_v1.types.tags",
}


from .services.tag_service import TagServiceClient
from .services.tag_service import TagServiceAsyncClient

from .types.tags import BatchCreateTagsRequest
from .types.tags import BatchCreateTagsResponse
from .types.tags import BatchDeleteTagsRequest
from .types.tags import BatchGetTagsRequest
from .types.tags import BatchGetTagsResponse
from .types.tags import BatchUpdateTagsRequest
from .types.tags import BatchUpdateTagsResponse
from .types.tags import CreateTagRequest
from .types.tags import GetTagRequest
from .types.tags import ListTagsRequest
from .types.tags import ListTagsResponse
from .types.tags import Tag
from .types.tags import UpdateTagRequest

__all__ = (
    'TagServiceAsyncClient',
'BatchCreateTagsRequest',
'BatchCreateTagsResponse',
'BatchDeleteTagsRequest',
'BatchGetTagsRequest',
'BatchGetTagsResponse',
'BatchUpdateTagsRequest',
'BatchUpdateTagsResponse',
'CreateTagRequest',
'GetTagRequest',
'ListTagsRequest',
'ListTagsResponse',
'Tag',
'TagServiceClient',
'UpdateTagRequest',
)

api_core.check_python_version("acme_tags._gapic.acme.tags_v1")
api_core.check_dependency_versions("acme_tags._gapic.acme.tags_v1")
