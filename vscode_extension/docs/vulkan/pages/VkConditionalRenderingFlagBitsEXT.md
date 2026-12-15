[**VkConditionalRenderingFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkConditionalRenderingFlagBitsEXT.html) — Specify the behavior of conditional rendering

Bits which **can** be set in [vkCmdBeginConditionalRenderingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginConditionalRenderingEXT.html)::`flags`, specifying the behavior of conditional rendering, are:

```c
// Provided by VK_EXT_conditional_rendering
typedef enum VkConditionalRenderingFlagBitsEXT {
    VK_CONDITIONAL_RENDERING_INVERTED_BIT_EXT = 0x00000001,
} VkConditionalRenderingFlagBitsEXT;
```

## Description

- [VK\_CONDITIONAL\_RENDERING\_INVERTED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConditionalRenderingFlagBitsEXT.html) specifies the condition used to determine whether to discard rendering commands or not. That is, if the 32-bit predicate read from `buffer` memory at `offset` is zero, the rendering commands are not discarded, and if non zero, then they are discarded.

## See Also

[VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html), [VkConditionalRenderingFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConditionalRenderingFlagsEXT.html)
