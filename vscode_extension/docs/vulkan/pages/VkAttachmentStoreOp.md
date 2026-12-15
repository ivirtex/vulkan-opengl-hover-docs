[**VkAttachmentStoreOp**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) — Specify how contents of an attachment are treated at the end of the subpass where it is last used

Possible values of [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html)::`storeOp` and `stencilStoreOp`, specifying how the contents of the attachment are treated, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkAttachmentStoreOp {
    VK_ATTACHMENT_STORE_OP_STORE = 0,
    VK_ATTACHMENT_STORE_OP_DONT_CARE = 1,
  // Provided by VK_VERSION_1_3
    VK_ATTACHMENT_STORE_OP_NONE = 1000301000,
  // Provided by VK_KHR_dynamic_rendering, VK_KHR_load_store_op_none
    VK_ATTACHMENT_STORE_OP_NONE_KHR = VK_ATTACHMENT_STORE_OP_NONE,
  // Provided by VK_QCOM_render_pass_store_ops
    VK_ATTACHMENT_STORE_OP_NONE_QCOM = VK_ATTACHMENT_STORE_OP_NONE,
  // Provided by VK_EXT_load_store_op_none
    VK_ATTACHMENT_STORE_OP_NONE_EXT = VK_ATTACHMENT_STORE_OP_NONE,
} VkAttachmentStoreOp;
```

## Description

- [VK\_ATTACHMENT\_STORE\_OP\_STORE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) specifies the contents generated during the render pass and within the render area are written to memory. For attachments with a depth/stencil format, this uses the access type [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). For attachments with a color format, this uses the access type [VK\_ACCESS\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).
- [VK\_ATTACHMENT\_STORE\_OP\_DONT\_CARE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) specifies the contents within the render area are not needed after rendering, and **may** be discarded; the contents of the attachment will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) inside the render area. For attachments with a depth/stencil format, this uses the access type [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). For attachments with a color format, this uses the access type [VK\_ACCESS\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).
- [VK\_ATTACHMENT\_STORE\_OP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) specifies the contents within the render area are not accessed by the store operation as long as no values are written to the attachment during the render pass. If values are written during the render pass, this behaves identically to [VK\_ATTACHMENT\_STORE\_OP\_DONT\_CARE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) and with matching access semantics.

> [VK\_ATTACHMENT\_STORE\_OP\_DONT\_CARE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) **can** cause contents generated during previous render passes to be discarded before reaching memory, even if no write to the attachment occurs during the current render pass.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html), [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html), [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html)
