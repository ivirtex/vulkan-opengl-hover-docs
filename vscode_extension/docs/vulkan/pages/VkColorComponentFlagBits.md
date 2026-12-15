[**VkColorComponentFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlagBits.html) — Bitmask controlling which components are written to the framebuffer

Bits which **can** be set in [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html)::`colorWriteMask`, determining whether the final color values R, G, B and A are written to the framebuffer attachment, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkColorComponentFlagBits {
    VK_COLOR_COMPONENT_R_BIT = 0x00000001,
    VK_COLOR_COMPONENT_G_BIT = 0x00000002,
    VK_COLOR_COMPONENT_B_BIT = 0x00000004,
    VK_COLOR_COMPONENT_A_BIT = 0x00000008,
} VkColorComponentFlagBits;
```

## Description

- [VK\_COLOR\_COMPONENT\_R\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlagBits.html) specifies that the R value is written to the color attachment for the appropriate sample. Otherwise, the value in memory is unmodified.
- [VK\_COLOR\_COMPONENT\_G\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlagBits.html) specifies that the G value is written to the color attachment for the appropriate sample. Otherwise, the value in memory is unmodified.
- [VK\_COLOR\_COMPONENT\_B\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlagBits.html) specifies that the B value is written to the color attachment for the appropriate sample. Otherwise, the value in memory is unmodified.
- [VK\_COLOR\_COMPONENT\_A\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlagBits.html) specifies that the A value is written to the color attachment for the appropriate sample. Otherwise, the value in memory is unmodified.

The color write mask operation is applied regardless of whether blending is enabled.

The color write mask operation is applied only if [Color Write Enable](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-color-write-enable) is enabled for the respective attachment. Otherwise the color write mask is ignored and writes to all components of the attachment are disabled.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkColorComponentFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlags.html)
