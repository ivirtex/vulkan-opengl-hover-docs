[**VkClearRect**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearRect.html) — Structure specifying a clear rectangle

The `VkClearRect` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkClearRect {
    VkRect2D rect;
    uint32_t baseArrayLayer;
    uint32_t layerCount;
} VkClearRect;
```

## Members

- `rect` is the two-dimensional region to be cleared.
- `baseArrayLayer` is the first layer to be cleared.
- `layerCount` is the number of layers to clear.

## Description

The layers [`baseArrayLayer`, `baseArrayLayer` + `layerCount`) counting from the base layer of the attachment image view are cleared.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [vkCmdClearAttachments](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html)
