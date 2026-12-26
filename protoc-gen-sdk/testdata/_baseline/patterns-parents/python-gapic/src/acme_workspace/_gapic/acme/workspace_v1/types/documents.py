# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.workspace.v1',
    manifest={
        'Folder',
        'Document',
        'GetFolderRequest',
        'ListFoldersRequest',
        'ListFoldersResponse',
        'GetDocumentRequest',
        'ListDocumentsRequest',
        'ListDocumentsResponse',
    },
)


class Folder(proto.Message):
    r"""A folder.

    Attributes:
        name (str):
            The name of the folder.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class Document(proto.Message):
    r"""A document, under a project or under a folder.

    Attributes:
        name (str):
            The name of the document, with either parent.
        title (str):
            The title of the document.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetFolderRequest(proto.Message):
    r"""The request of GetFolder.

    Attributes:
        name (str):
            The name of the folder.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListFoldersRequest(proto.Message):
    r"""The request of ListFolders.

    Attributes:
        page_size (int):
            The most folders to return.
        page_token (str):
            A page token from a previous ListFolders.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListFoldersResponse(proto.Message):
    r"""The response of ListFolders.

    Attributes:
        folders (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.Folder]):
            The folders.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    folders: MutableSequence['Folder'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Folder',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetDocumentRequest(proto.Message):
    r"""The request of GetDocument.

    Attributes:
        name (str):
            The name of the document.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListDocumentsRequest(proto.Message):
    r"""The request of ListDocuments.

    Attributes:
        parent (str):
            The project or the folder.
        page_size (int):
            The most documents to return.
        page_token (str):
            A page token from a previous ListDocuments.
    """

    parent: str = proto.Field(
        proto.STRING,
        number=1,
    )
    page_size: int = proto.Field(
        proto.INT32,
        number=2,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=3,
    )


class ListDocumentsResponse(proto.Message):
    r"""The response of ListDocuments.

    Attributes:
        documents (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.Document]):
            The documents.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    documents: MutableSequence['Document'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Document',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
