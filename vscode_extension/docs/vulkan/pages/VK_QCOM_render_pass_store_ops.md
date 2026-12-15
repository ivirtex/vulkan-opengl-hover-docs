[**VK_QCOM_render_pass_store_ops**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_render_pass_store_ops.html) — device extension

## Description

Render pass attachments **can** be read-only for the duration of a render pass.

Examples include input attachments and depth attachments where depth tests are enabled but depth writes are not enabled.

In such cases, there **can** be no contents generated for an attachment within the render area.

This extension adds a new [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) [VK\_ATTACHMENT\_STORE\_OP\_NONE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) specifying that the contents within the render area **may** not be written to memory, but that the prior contents of the attachment in memory are preserved. However, if any contents were generated within the render area during rendering, the contents of the attachment will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) inside the render area.

> The [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) [VK\_ATTACHMENT\_STORE\_OP\_STORE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) **may** force an implementation to assume that the attachment was written and force an implementation to flush data to memory or to a higher level cache. The [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) [VK\_ATTACHMENT\_STORE\_OP\_NONE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) **may** allow an implementation to assume that the attachment was not written and allow an implementation to avoid such a flush.

## New Enum Constants

- `VK_QCOM_RENDER_PASS_STORE_OPS_EXTENSION_NAME`
- `VK_QCOM_RENDER_PASS_STORE_OPS_SPEC_VERSION`
- Extending [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html):

  - [VK\_ATTACHMENT\_STORE\_OP\_NONE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html)
