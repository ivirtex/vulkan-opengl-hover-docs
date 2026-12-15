[**VK_KHR_load_store_op_none**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_load_store_op_none.html) — device extension

## Description

This extension provides [VK\_ATTACHMENT\_LOAD\_OP\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) and [VK\_ATTACHMENT\_STORE\_OP\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html), which are identically promoted from the `VK_EXT_load_store_op_none` extension.

## New Enum Constants

- `VK_KHR_LOAD_STORE_OP_NONE_EXTENSION_NAME`
- `VK_KHR_LOAD_STORE_OP_NONE_SPEC_VERSION`
- Extending [VkAttachmentLoadOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html):

  - [VK\_ATTACHMENT\_LOAD\_OP\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html)
- Extending [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html):

  - [VK\_ATTACHMENT\_STORE\_OP\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

> While [VK\_ATTACHMENT\_STORE\_OP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) is part of Vulkan 1.3, this extension was not promoted to core Vulkan 1.3 either in whole or in part. This functionality was promoted from `VK_KHR_dynamic_rendering`.
