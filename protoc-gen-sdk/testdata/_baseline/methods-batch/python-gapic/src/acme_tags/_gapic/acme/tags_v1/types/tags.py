# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore

import google.protobuf.field_mask_pb2 as field_mask_pb2  # type: ignore


__protobuf__ = proto.module(
    package='acme.tags.v1',
    manifest={
        'Tag',
        'GetTagRequest',
        'CreateTagRequest',
        'UpdateTagRequest',
        'ListTagsRequest',
        'ListTagsResponse',
        'BatchGetTagsRequest',
        'BatchGetTagsResponse',
        'BatchCreateTagsRequest',
        'BatchCreateTagsResponse',
        'BatchUpdateTagsRequest',
        'BatchUpdateTagsResponse',
        'BatchDeleteTagsRequest',
    },
)


class Tag(proto.Message):
    r"""A tag.

    Attributes:
        name (str):
            The name of the tag.
        label (str):
            The label the tag shows.
        etag (str):
            The etag of the tag (AIP-154).
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    label: str = proto.Field(
        proto.STRING,
        number=2,
    )
    etag: str = proto.Field(
        proto.STRING,
        number=3,
    )


class GetTagRequest(proto.Message):
    r"""The request of GetTag.

    Attributes:
        name (str):
            The name of the tag.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class CreateTagRequest(proto.Message):
    r"""The request of CreateTag, the element of
    BatchCreateTagsRequest.

    Attributes:
        tag_id (str):
            The id of the tag; the server chooses one
            when empty.
        tag (acme_tags._gapic.acme.tags_v1.types.Tag):
            The tag to create.
    """

    tag_id: str = proto.Field(
        proto.STRING,
        number=1,
    )
    tag: 'Tag' = proto.Field(
        proto.MESSAGE,
        number=2,
        message='Tag',
    )


class UpdateTagRequest(proto.Message):
    r"""The request of UpdateTag, the element of
    BatchUpdateTagsRequest.

    Attributes:
        tag (acme_tags._gapic.acme.tags_v1.types.Tag):
            The tag, its name identifying which.
        update_mask (google.protobuf.field_mask_pb2.FieldMask):
            The fields to update.
    """

    tag: 'Tag' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Tag',
    )
    update_mask: field_mask_pb2.FieldMask = proto.Field(
        proto.MESSAGE,
        number=2,
        message=field_mask_pb2.FieldMask,
    )


class ListTagsRequest(proto.Message):
    r"""The request of ListTags.

    Attributes:
        page_size (int):
            The most tags to return.
        page_token (str):
            A page token from a previous ListTags.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListTagsResponse(proto.Message):
    r"""The response of ListTags.

    Attributes:
        tags (MutableSequence[acme_tags._gapic.acme.tags_v1.types.Tag]):
            The tags.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    tags: MutableSequence['Tag'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Tag',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class BatchGetTagsRequest(proto.Message):
    r"""The request of BatchGetTags.

    Attributes:
        names (MutableSequence[str]):
            The names of the tags.
    """

    names: MutableSequence[str] = proto.RepeatedField(
        proto.STRING,
        number=1,
    )


class BatchGetTagsResponse(proto.Message):
    r"""The response of BatchGetTags.

    Attributes:
        tags (MutableSequence[acme_tags._gapic.acme.tags_v1.types.Tag]):
            The tags, in the order of the request.
    """

    tags: MutableSequence['Tag'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Tag',
    )


class BatchCreateTagsRequest(proto.Message):
    r"""The request of BatchCreateTags.

    Attributes:
        requests (MutableSequence[acme_tags._gapic.acme.tags_v1.types.CreateTagRequest]):
            The requests, one per tag to create.
    """

    requests: MutableSequence['CreateTagRequest'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='CreateTagRequest',
    )


class BatchCreateTagsResponse(proto.Message):
    r"""The response of BatchCreateTags.

    Attributes:
        tags (MutableSequence[acme_tags._gapic.acme.tags_v1.types.Tag]):
            The tags created, in the order of the
            request.
    """

    tags: MutableSequence['Tag'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Tag',
    )


class BatchUpdateTagsRequest(proto.Message):
    r"""The request of BatchUpdateTags.

    Attributes:
        requests (MutableSequence[acme_tags._gapic.acme.tags_v1.types.UpdateTagRequest]):
            The requests, one per tag to update.
    """

    requests: MutableSequence['UpdateTagRequest'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='UpdateTagRequest',
    )


class BatchUpdateTagsResponse(proto.Message):
    r"""The response of BatchUpdateTags.

    Attributes:
        tags (MutableSequence[acme_tags._gapic.acme.tags_v1.types.Tag]):
            The tags updated, in the order of the
            request.
    """

    tags: MutableSequence['Tag'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Tag',
    )


class BatchDeleteTagsRequest(proto.Message):
    r"""The request of BatchDeleteTags.

    Attributes:
        names (MutableSequence[str]):
            The names of the tags to delete.
    """

    names: MutableSequence[str] = proto.RepeatedField(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
