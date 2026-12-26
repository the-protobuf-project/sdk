# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore

import google.protobuf.field_mask_pb2 as field_mask_pb2  # type: ignore
import google.protobuf.timestamp_pb2 as timestamp_pb2  # type: ignore


__protobuf__ = proto.module(
    package='acme.shop.v1',
    manifest={
        'Shelf',
        'Label',
        'Book',
        'CreateShelfRequest',
        'GetShelfRequest',
        'ListShelvesRequest',
        'ListShelvesResponse',
        'UpdateShelfRequest',
        'DeleteShelfRequest',
        'CreateBookRequest',
        'GetBookRequest',
        'ListBooksRequest',
        'ListBooksResponse',
        'LendBookRequest',
    },
)


class Shelf(proto.Message):
    r"""A shelf of books.

    Attributes:
        name (str):
            The shelf's name.
        theme (str):
            What is on it.
        etag (str):
            The etag (AIP-154).
        label (acme._gapic.acme.shop_v1.types.Label):
            The shelf's label.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    theme: str = proto.Field(
        proto.STRING,
        number=2,
    )
    etag: str = proto.Field(
        proto.STRING,
        number=3,
    )
    label: 'Label' = proto.Field(
        proto.MESSAGE,
        number=4,
        message='Label',
    )


class Label(proto.Message):
    r"""A label on a shelf. inventory.v1 declares a Label too: SDKs
    that put every package's types in one namespace resolve the
    clash with sdk.yaml's naming.

    Attributes:
        text (str):
            The text on the label.
    """

    text: str = proto.Field(
        proto.STRING,
        number=1,
    )


class Book(proto.Message):
    r"""A book.

    Attributes:
        name (str):
            The book's name.
        title (str):
            Its title.
        due_time (google.protobuf.timestamp_pb2.Timestamp):
            When it is due back, if lent.
        state (acme._gapic.acme.shop_v1.types.Book.State):
            Its state.
    """
    class State(proto.Enum):
        r"""A book's state.

        Values:
            STATE_UNSPECIFIED (0):
                Unset.
            SHELVED (1):
                On its shelf.
            LENT (2):
                Lent out.
        """
        STATE_UNSPECIFIED = 0
        SHELVED = 1
        LENT = 2

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )
    due_time: timestamp_pb2.Timestamp = proto.Field(
        proto.MESSAGE,
        number=3,
        message=timestamp_pb2.Timestamp,
    )
    state: State = proto.Field(
        proto.ENUM,
        number=4,
        enum=State,
    )


class CreateShelfRequest(proto.Message):
    r"""The request of CreateShelf.

    Attributes:
        shelf_id (str):
            The id of the shelf; the server chooses one
            when empty.
        shelf (acme._gapic.acme.shop_v1.types.Shelf):
            The shelf to create.
    """

    shelf_id: str = proto.Field(
        proto.STRING,
        number=1,
    )
    shelf: 'Shelf' = proto.Field(
        proto.MESSAGE,
        number=2,
        message='Shelf',
    )


class GetShelfRequest(proto.Message):
    r"""The request of GetShelf.

    Attributes:
        name (str):
            The shelf's name.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListShelvesRequest(proto.Message):
    r"""The request of ListShelves.

    Attributes:
        page_size (int):
            The most shelves to return.
        page_token (str):
            A page token from a previous ListShelves.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListShelvesResponse(proto.Message):
    r"""The response of ListShelves.

    Attributes:
        shelves (MutableSequence[acme._gapic.acme.shop_v1.types.Shelf]):
            The shelves.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    shelves: MutableSequence['Shelf'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Shelf',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class UpdateShelfRequest(proto.Message):
    r"""The request of UpdateShelf.

    Attributes:
        shelf (acme._gapic.acme.shop_v1.types.Shelf):
            The shelf, its name identifying which.
        update_mask (google.protobuf.field_mask_pb2.FieldMask):
            The fields to update.
    """

    shelf: 'Shelf' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Shelf',
    )
    update_mask: field_mask_pb2.FieldMask = proto.Field(
        proto.MESSAGE,
        number=2,
        message=field_mask_pb2.FieldMask,
    )


class DeleteShelfRequest(proto.Message):
    r"""The request of DeleteShelf.

    Attributes:
        name (str):
            The shelf's name.
        etag (str):
            The etag the shelf must have.
        force (bool):
            Delete the shelf's books with it; without
            force, a shelf with books is not deleted.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    etag: str = proto.Field(
        proto.STRING,
        number=2,
    )
    force: bool = proto.Field(
        proto.BOOL,
        number=3,
    )


class CreateBookRequest(proto.Message):
    r"""The request of CreateBook.

    Attributes:
        parent (str):
            The shelf.
        book_id (str):
            The id of the book; the server chooses one
            when empty.
        book (acme._gapic.acme.shop_v1.types.Book):
            The book to create.
    """

    parent: str = proto.Field(
        proto.STRING,
        number=1,
    )
    book_id: str = proto.Field(
        proto.STRING,
        number=2,
    )
    book: 'Book' = proto.Field(
        proto.MESSAGE,
        number=3,
        message='Book',
    )


class GetBookRequest(proto.Message):
    r"""The request of GetBook.

    Attributes:
        name (str):
            The book's name.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListBooksRequest(proto.Message):
    r"""The request of ListBooks.

    Attributes:
        parent (str):
            The shelf.
        page_size (int):
            The most books to return.
        page_token (str):
            A page token from a previous ListBooks.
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


class ListBooksResponse(proto.Message):
    r"""The response of ListBooks.

    Attributes:
        books (MutableSequence[acme._gapic.acme.shop_v1.types.Book]):
            The books.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    books: MutableSequence['Book'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Book',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class LendBookRequest(proto.Message):
    r"""The request of LendBook.

    Attributes:
        name (str):
            The book's name.
        borrower (str):
            To whom.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    borrower: str = proto.Field(
        proto.STRING,
        number=2,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
