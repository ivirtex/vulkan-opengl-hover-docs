[**VkFrameBoundaryFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryFlagBitsEXT.html) — Bitmask specifying whether a queue submission is the last one for a given frame

The bit which **can** be set in [VkFrameBoundaryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryEXT.html)::`flags` is:

```c
// Provided by VK_EXT_frame_boundary
typedef enum VkFrameBoundaryFlagBitsEXT {
    VK_FRAME_BOUNDARY_FRAME_END_BIT_EXT = 0x00000001,
} VkFrameBoundaryFlagBitsEXT;
```

## Description

- [VK\_FRAME\_BOUNDARY\_FRAME\_END\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryFlagBitsEXT.html) specifies that this queue submission is the last one for this frame, i.e. once this queue submission has terminated, then the work for this frame is completed.

## See Also

[VK\_EXT\_frame\_boundary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_frame_boundary.html), [VkFrameBoundaryFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryFlagsEXT.html)
