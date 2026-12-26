# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.docs.v1',
    manifest={
        'Folder',
        'Doc',
        'GetFolderRequest',
        'ListFoldersRequest',
        'ListFoldersResponse',
        'ListDocsRequest',
        'ListDocsResponse',
        'GetDocRequest',
        'ArchiveDocRequest',
        'ImportDocsRequest',
        'ImportDocsResponse',
        'NormalizeTextRequest',
        'NormalizeTextResponse',
        'ExportDocRequest',
        'ExportDocResponse',
        'DuplicateDocRequest',
    },
)


class Folder(proto.Message):
    r"""A folder.

    Attributes:
        name (str):
            The name of the folder.
        title (str):
            The title of the folder.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Doc(proto.Message):
    r"""A document in a folder.

    Attributes:
        name (str):
            The name of the document.
        title (str):
            The title of the document.
        archived (bool):
            Whether the document is archived.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )
    archived: bool = proto.Field(
        proto.BOOL,
        number=3,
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
        folders (MutableSequence[acme_docs._gapic.acme.docs_v1.types.Folder]):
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


class ListDocsRequest(proto.Message):
    r"""The request of ListDocs.

    Attributes:
        parent (str):
            The folder.
        page_size (int):
            The most documents to return.
        page_token (str):
            A page token from a previous ListDocs.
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


class ListDocsResponse(proto.Message):
    r"""The response of ListDocs.

    Attributes:
        docs (MutableSequence[acme_docs._gapic.acme.docs_v1.types.Doc]):
            The documents.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    docs: MutableSequence['Doc'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Doc',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetDocRequest(proto.Message):
    r"""The request of GetDoc.

    Attributes:
        name (str):
            The name of the document.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ArchiveDocRequest(proto.Message):
    r"""The request of ArchiveDoc.

    Attributes:
        name (str):
            The name of the document.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ImportDocsRequest(proto.Message):
    r"""The request of ImportDocs.

    Attributes:
        parent (str):
            The folder to import into.
        uris (MutableSequence[str]):
            The locations of the documents to import.
    """

    parent: str = proto.Field(
        proto.STRING,
        number=1,
    )
    uris: MutableSequence[str] = proto.RepeatedField(
        proto.STRING,
        number=2,
    )


class ImportDocsResponse(proto.Message):
    r"""The response of ImportDocs.

    Attributes:
        docs (MutableSequence[acme_docs._gapic.acme.docs_v1.types.Doc]):
            The documents imported.
    """

    docs: MutableSequence['Doc'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Doc',
    )


class NormalizeTextRequest(proto.Message):
    r"""The request of NormalizeText.

    Attributes:
        text (str):
            The text to normalize.
    """

    text: str = proto.Field(
        proto.STRING,
        number=1,
    )


class NormalizeTextResponse(proto.Message):
    r"""The response of NormalizeText.

    Attributes:
        text (str):
            The normalized text.
    """

    text: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ExportDocRequest(proto.Message):
    r"""The request of ExportDoc.

    Attributes:
        name (str):
            The name of the document.
        format_ (str):
            The format to export to, such as "pdf".
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    format_: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ExportDocResponse(proto.Message):
    r"""The response of ExportDoc.

    Attributes:
        content (bytes):
            The exported content.
    """

    content: bytes = proto.Field(
        proto.BYTES,
        number=1,
    )


class DuplicateDocRequest(proto.Message):
    r"""The request of DuplicateDoc.

    Attributes:
        name (str):
            The name of the document.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
