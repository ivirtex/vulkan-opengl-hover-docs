[**VkAttachmentLoadOp**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) — Specify how contents of an attachment are treated at the beginning of the subpass where it is first used

Load operations that **can** be used for a render pass are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkAttachmentLoadOp {
    VK_ATTACHMENT_LOAD_OP_LOAD = 0,
    VK_ATTACHMENT_LOAD_OP_CLEAR = 1,
    VK_ATTACHMENT_LOAD_OP_DONT_CARE = 2,
  // Provided by VK_VERSION_1_4
    VK_ATTACHMENT_LOAD_OP_NONE = 1000400000,
  // Provided by VK_EXT_load_store_op_none
    VK_ATTACHMENT_LOAD_OP_NONE_EXT = VK_ATTACHMENT_LOAD_OP_NONE,
  // Provided by VK_KHR_load_store_op_none
    VK_ATTACHMENT_LOAD_OP_NONE_KHR = VK_ATTACHMENT_LOAD_OP_NONE,
} VkAttachmentLoadOp;
```

## Description

- [VK\_ATTACHMENT\_LOAD\_OP\_LOAD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) specifies that the previous contents of the image within the render area will be preserved as the initial values. For attachments with a depth/stencil format, this uses the access type [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). For attachments with a color format, this uses the access type [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).
- [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) specifies that the contents within the render area will be cleared to a uniform value, which is specified when a render pass instance is begun. For attachments with a depth/stencil format, this uses the access type [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). For attachments with a color format, this uses the access type [VK\_ACCESS\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).
- [VK\_ATTACHMENT\_LOAD\_OP\_DONT\_CARE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) specifies that the previous contents within the area need not be preserved; the contents of the attachment will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) inside the render area. For attachments with a depth/stencil format, this uses the access type [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). For attachments with a color format, this uses the access type [VK\_ACCESS\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).
- [VK\_ATTACHMENT\_LOAD\_OP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) specifies that the previous contents of the image will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) inside the render pass. No access type is used as the image is not accessed.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html), [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html), [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html)
