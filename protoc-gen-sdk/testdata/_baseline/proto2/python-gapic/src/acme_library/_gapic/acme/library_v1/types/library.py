# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.library.v1',
    manifest={
        'Binding',
        'Book',
        'CreateBookRequest',
        'GetBookRequest',
        'ListBooksRequest',
        'ListBooksResponse',
    },
)


class Binding(proto.Enum):
    r"""The binding of a book. A proto2 enum is closed: a value not
    listed here is an unknown field, not a number.

    Values:
        BINDING_UNSPECIFIED (0):
            Unset.
        BINDING_PAPERBACK (1):
            Soft covers.
        BINDING_HARDCOVER (2):
            Hard covers.
    """
    BINDING_UNSPECIFIED = 0
    BINDING_PAPERBACK = 1
    BINDING_HARDCOVER = 2


class Book(proto.Message):
    r"""A book.

    Attributes:
        review (acme_library._gapic.acme.library_v1.types.Book.Review):

        name (str):
            The name of the book.
        title (str):
            The title of the book: a required field.
        page_count (int):
            The number of pages: an optional field with a
            default.
        binding (acme_library._gapic.acme.library_v1.types.Binding):
            The binding of the book: an optional field of
            a closed enum, with an enum default.
        tags (MutableSequence[str]):
            The tags of the book.
        ratings (MutableSequence[int]):
            The ratings the book got, packed on the wire.
    """

    class Review(proto.Message):
        r"""A review of a book: a proto2 group, which is a field and a
        nested message in one.

        Attributes:
            text (str):
                What the reviewer wrote.
            stars (int):
                The stars given, one to five.
        """

        text: str = proto.Field(
            proto.STRING,
            number=8,
        )
        stars: int = proto.Field(
            proto.INT32,
            number=9,
        )

    review: Review = proto.Field(
        proto.GROUP,
        number=7,
        group=Review,
    )
    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )
    page_count: int = proto.Field(
        proto.INT32,
        number=3,
    )
    binding: 'Binding' = proto.Field(
        proto.ENUM,
        number=4,
        enum='Binding',
    )
    tags: MutableSequence[str] = proto.RepeatedField(
        proto.STRING,
        number=5,
    )
    ratings: MutableSequence[int] = proto.RepeatedField(
        proto.INT32,
        number=6,
    )


class CreateBookRequest(proto.Message):
    r"""The request of CreateBook.

    Attributes:
        book (acme_library._gapic.acme.library_v1.types.Book):
            The book to create.
        book_id (str):
            The ID of the book, unique among books.
    """

    book: 'Book' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Book',
    )
    book_id: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetBookRequest(proto.Message):
    r"""The request of GetBook.

    Attributes:
        name (str):
            The name of the book.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListBooksRequest(proto.Message):
    r"""The request of ListBooks.

    Attributes:
        page_size (int):
            The maximum number of books to return.
        page_token (str):
            The page token of a previous ListBooks call.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListBooksResponse(proto.Message):
    r"""The response of ListBooks.

    Attributes:
        books (MutableSequence[acme_library._gapic.acme.library_v1.types.Book]):
            The books.
        next_page_token (str):
            The token of the next page; empty on the
            last.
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


__all__ = tuple(sorted(__protobuf__.manifest))
