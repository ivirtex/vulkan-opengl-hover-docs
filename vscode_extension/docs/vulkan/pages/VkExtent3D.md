[**VkExtent3D**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html) — Structure specifying a three-dimensional extent

A three-dimensional extent is defined by the structure:

```c
// Provided by VK_VERSION_1_0
typedef struct VkExtent3D {
    uint32_t width;
    uint32_t height;
    uint32_t depth;
} VkExtent3D;
```

## Members

- `width` is the width of the extent.
- `height` is the height of the extent.
- `depth` is the depth of the extent.
