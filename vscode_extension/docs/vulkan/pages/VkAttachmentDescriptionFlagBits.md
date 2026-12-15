[**VkAttachmentDescriptionFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html) — Bitmask specifying additional properties of an attachment

Bits which **can** be set in [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html)::`flags`, describing additional properties of the attachment, are:

> This functionality is superseded by [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef enum VkAttachmentDescriptionFlagBits {
    VK_ATTACHMENT_DESCRIPTION_MAY_ALIAS_BIT = 0x00000001,
  // Provided by VK_KHR_maintenance10
    VK_ATTACHMENT_DESCRIPTION_RESOLVE_SKIP_TRANSFER_FUNCTION_BIT_KHR = 0x00000002,
  // Provided by VK_KHR_maintenance10
    VK_ATTACHMENT_DESCRIPTION_RESOLVE_ENABLE_TRANSFER_FUNCTION_BIT_KHR = 0x00000004,
} VkAttachmentDescriptionFlagBits;
```

## Description

- [VK\_ATTACHMENT\_DESCRIPTION\_MAY\_ALIAS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html) specifies that the attachment aliases the same device memory as other attachments.
- [VK\_ATTACHMENT\_DESCRIPTION\_RESOLVE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html) specifies that resolve operations happening to an sRGB encoded attachment **must** not convert samples from nonlinear to linear before averaging.
- [VK\_ATTACHMENT\_DESCRIPTION\_RESOLVE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html) specifies that resolve operations happening to an sRGB encoded attachment **must** convert samples from nonlinear to linear before averaging.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAttachmentDescriptionFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlags.html)
