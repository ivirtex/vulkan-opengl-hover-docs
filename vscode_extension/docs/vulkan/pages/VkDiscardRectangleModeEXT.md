[**VkDiscardRectangleModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) — Specify the discard rectangle mode

[VkDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) values are:

```c
// Provided by VK_EXT_discard_rectangles
typedef enum VkDiscardRectangleModeEXT {
    VK_DISCARD_RECTANGLE_MODE_INCLUSIVE_EXT = 0,
    VK_DISCARD_RECTANGLE_MODE_EXCLUSIVE_EXT = 1,
} VkDiscardRectangleModeEXT;
```

## Description

- [VK\_DISCARD\_RECTANGLE\_MODE\_INCLUSIVE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) specifies that the discard rectangle test is inclusive.
- [VK\_DISCARD\_RECTANGLE\_MODE\_EXCLUSIVE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) specifies that the discard rectangle test is exclusive.

## See Also

[VK\_EXT\_discard\_rectangles](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_discard_rectangles.html), [VkPipelineDiscardRectangleStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateInfoEXT.html), [vkCmdSetDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleModeEXT.html)
