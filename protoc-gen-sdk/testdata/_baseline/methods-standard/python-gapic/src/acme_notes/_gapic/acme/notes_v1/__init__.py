# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acme_notes._gapic.acme.notes_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acme_notes._gapic.acme.notes_v1.services.note_service",
"acme_notes._gapic.acme.notes_v1.types.notes",
}


from .services.note_service import NoteServiceClient
from .services.note_service import NoteServiceAsyncClient

from .types.notes import CreateNoteRequest
from .types.notes import DeleteNoteRequest
from .types.notes import GetNoteRequest
from .types.notes import ListNotesRequest
from .types.notes import ListNotesResponse
from .types.notes import Note
from .types.notes import UndeleteNoteRequest
from .types.notes import UpdateNoteRequest

__all__ = (
    'NoteServiceAsyncClient',
'CreateNoteRequest',
'DeleteNoteRequest',
'GetNoteRequest',
'ListNotesRequest',
'ListNotesResponse',
'Note',
'NoteServiceClient',
'UndeleteNoteRequest',
'UpdateNoteRequest',
)

api_core.check_python_version("acme_notes._gapic.acme.notes_v1")
api_core.check_dependency_versions("acme_notes._gapic.acme.notes_v1")
