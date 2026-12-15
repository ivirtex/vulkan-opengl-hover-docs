[**VkIndirectStateFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectStateFlagBitsNV.html) — Bitmask specifying state that can be altered on the device

A subset of the graphics pipeline state **can** be altered using indirect state flags:

```c
// Provided by VK_NV_device_generated_commands
typedef enum VkIndirectStateFlagBitsNV {
    VK_INDIRECT_STATE_FLAG_FRONTFACE_BIT_NV = 0x00000001,
} VkIndirectStateFlagBitsNV;
```

## Description

- [VK\_INDIRECT\_STATE\_FLAG\_FRONTFACE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectStateFlagBitsNV.html) allows to toggle the [VkFrontFace](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html) rasterization state for subsequent drawing commands.

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkIndirectStateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectStateFlagsNV.html)
