[**VkRect2D**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) — Structure specifying a two-dimensional subregion

Rectangles are used to describe a specified rectangular region of pixels within an image or framebuffer. Rectangles include both an offset and an extent of the same dimensionality, as described above. Two-dimensional rectangles are defined by the structure

```c
// Provided by VK_VERSION_1_0
typedef struct VkRect2D {
    VkOffset2D offset;
    VkExtent2D extent;
} VkRect2D;
```

## Members

- `offset` is a [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html) specifying the rectangle offset.
- `extent` is a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) specifying the rectangle extent.
