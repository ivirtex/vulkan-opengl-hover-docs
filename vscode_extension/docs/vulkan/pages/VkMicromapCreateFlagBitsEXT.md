[**VkMicromapCreateFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html) — Bitmask specifying additional creation parameters for micromap

Bits which **can** be set in [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html)::`createFlags`, specifying additional creation parameters for micromaps, are:

```c
// Provided by VK_EXT_opacity_micromap
typedef enum VkMicromapCreateFlagBitsEXT {
    VK_MICROMAP_CREATE_DEVICE_ADDRESS_CAPTURE_REPLAY_BIT_EXT = 0x00000001,
} VkMicromapCreateFlagBitsEXT;
```

## Description

- [VK\_MICROMAP\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html) specifies that the micromap’s address **can** be saved and reused on a subsequent run.

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkMicromapCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagsEXT.html)
