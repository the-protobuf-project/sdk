# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore

import google.protobuf.field_mask_pb2 as field_mask_pb2  # type: ignore
import google.protobuf.timestamp_pb2 as timestamp_pb2  # type: ignore


__protobuf__ = proto.module(
    package='acme.notes.v1',
    manifest={
        'Note',
        'GetNoteRequest',
        'ListNotesRequest',
        'ListNotesResponse',
        'CreateNoteRequest',
        'UpdateNoteRequest',
        'DeleteNoteRequest',
        'UndeleteNoteRequest',
    },
)


class Note(proto.Message):
    r"""A note.

    Attributes:
        name (str):
            The name of the note.
        title (str):
            The title of the note.
        body (str):
            The text of the note.
        etag (str):
            The etag of the note (AIP-154).
        create_time (google.protobuf.timestamp_pb2.Timestamp):
            When the note was created.
        update_time (google.protobuf.timestamp_pb2.Timestamp):
            When the note was last updated.
        delete_time (google.protobuf.timestamp_pb2.Timestamp):
            When the note was soft-deleted; unset while
            it is live.
        expire_time (google.protobuf.timestamp_pb2.Timestamp):
            When the soft-deleted note is removed for
            good.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )
    body: str = proto.Field(
        proto.STRING,
        number=3,
    )
    etag: str = proto.Field(
        proto.STRING,
        number=4,
    )
    create_time: timestamp_pb2.Timestamp = proto.Field(
        proto.MESSAGE,
        number=5,
        message=timestamp_pb2.Timestamp,
    )
    update_time: timestamp_pb2.Timestamp = proto.Field(
        proto.MESSAGE,
        number=6,
        message=timestamp_pb2.Timestamp,
    )
    delete_time: timestamp_pb2.Timestamp = proto.Field(
        proto.MESSAGE,
        number=7,
        message=timestamp_pb2.Timestamp,
    )
    expire_time: timestamp_pb2.Timestamp = proto.Field(
        proto.MESSAGE,
        number=8,
        message=timestamp_pb2.Timestamp,
    )


class GetNoteRequest(proto.Message):
    r"""The request of GetNote.

    Attributes:
        name (str):
            The name of the note.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListNotesRequest(proto.Message):
    r"""The request of ListNotes.

    Attributes:
        page_size (int):
            The most notes to return.
        page_token (str):
            A page token from a previous ListNotes.
        show_deleted (bool):
            Also list soft-deleted notes.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )
    show_deleted: bool = proto.Field(
        proto.BOOL,
        number=3,
    )


class ListNotesResponse(proto.Message):
    r"""The response of ListNotes.

    Attributes:
        notes (MutableSequence[acme_notes._gapic.acme.notes_v1.types.Note]):
            The notes.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    notes: MutableSequence['Note'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Note',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class CreateNoteRequest(proto.Message):
    r"""The request of CreateNote.

    Attributes:
        note_id (str):
            The id of the note; the server chooses one
            when empty.
        note (acme_notes._gapic.acme.notes_v1.types.Note):
            The note to create.
    """

    note_id: str = proto.Field(
        proto.STRING,
        number=1,
    )
    note: 'Note' = proto.Field(
        proto.MESSAGE,
        number=2,
        message='Note',
    )


class UpdateNoteRequest(proto.Message):
    r"""The request of UpdateNote.

    Attributes:
        note (acme_notes._gapic.acme.notes_v1.types.Note):
            The note, its name identifying which.
        update_mask (google.protobuf.field_mask_pb2.FieldMask):
            The fields to update.
    """

    note: 'Note' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Note',
    )
    update_mask: field_mask_pb2.FieldMask = proto.Field(
        proto.MESSAGE,
        number=2,
        message=field_mask_pb2.FieldMask,
    )


class DeleteNoteRequest(proto.Message):
    r"""The request of DeleteNote.

    Attributes:
        name (str):
            The name of the note.
        etag (str):
            The etag the note must have.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    etag: str = proto.Field(
        proto.STRING,
        number=2,
    )


class UndeleteNoteRequest(proto.Message):
    r"""The request of UndeleteNote.

    Attributes:
        name (str):
            The name of the soft-deleted note.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
