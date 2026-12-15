[**VkFramebufferCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html) — Bitmask specifying framebuffer properties

Bits which **can** be set in [VkFramebufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateInfo.html)::`flags`, specifying options for framebuffers, are:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_0
typedef enum VkFramebufferCreateFlagBits {
  // Provided by VK_VERSION_1_2
    VK_FRAMEBUFFER_CREATE_IMAGELESS_BIT = 0x00000001,
  // Provided by VK_KHR_imageless_framebuffer
    VK_FRAMEBUFFER_CREATE_IMAGELESS_BIT_KHR = VK_FRAMEBUFFER_CREATE_IMAGELESS_BIT,
} VkFramebufferCreateFlagBits;
```

## Description

- [VK\_FRAMEBUFFER\_CREATE\_IMAGELESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html) specifies that image views are not specified, and only attachment compatibility information will be provided via a [VkFramebufferAttachmentImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentImageInfo.html) structure.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFramebufferCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlags.html)
