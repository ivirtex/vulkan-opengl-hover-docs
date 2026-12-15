[**VK_EXT_load_store_op_none**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_load_store_op_none.html) — device extension

## Description

This extension incorporates [VK\_ATTACHMENT\_STORE\_OP\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) from `VK_QCOM_render_pass_store_ops`, enabling applications to avoid unnecessary synchronization when an attachment is not written during a render pass.

Additionally, [VK\_ATTACHMENT\_LOAD\_OP\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) is introduced to avoid unnecessary synchronization when an attachment is not used during a render pass at all. In combination with [VK\_ATTACHMENT\_STORE\_OP\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html), this is useful as an alternative to preserve attachments in applications that cannot decide if an attachment will be used in a render pass until after the necessary pipelines have been created.

## Promotion to `VK_KHR_load_store_op_none`

All functionality in this extension is included in `VK_KHR_load_store_op_none`, with the suffix changed to KHR. The original enum names are still available as aliases of the KHR functionality.

## New Enum Constants

- `VK_EXT_LOAD_STORE_OP_NONE_EXTENSION_NAME`
- `VK_EXT_LOAD_STORE_OP_NONE_SPEC_VERSION`
- Extending [VkAttachmentLoadOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html):

  - [VK\_ATTACHMENT\_LOAD\_OP\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html)
- Extending [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html):

  - [VK\_ATTACHMENT\_STORE\_OP\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html)

> While [VK\_ATTACHMENT\_STORE\_OP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) is part of Vulkan 1.3, this extension was not promoted to core either in whole or in part. This functionality was promoted from `VK_KHR_dynamic_rendering`.
