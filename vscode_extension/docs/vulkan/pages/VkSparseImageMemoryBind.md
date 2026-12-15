[**VkSparseImageMemoryBind**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBind.html) — Structure specifying sparse image memory bind

The `VkSparseImageMemoryBind` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseImageMemoryBind {
    VkImageSubresource subresource;
    VkOffset3D offset;
    VkExtent3D extent;
    VkDeviceMemory memory;
    VkDeviceSize memoryOffset;
    VkSparseMemoryBindFlags flags;
} VkSparseImageMemoryBind;
```

## Members

- `subresource` is the image *aspect* and region of interest in the image.
- `offset` are the coordinates of the first texel within the image subresource to bind.
- `extent` is the size in texels of the region within the image subresource to bind. The extent **must** be a multiple of the sparse image block dimensions, except when binding sparse image blocks along the edge of an image subresource it **can** instead be such that any coordinate of `offset` + `extent` equals the corresponding dimensions of the image subresource.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object that the sparse image blocks of the image are bound to. If `memory` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the sparse image blocks are unbound.
- `memoryOffset` is an offset into the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object. If `memory` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), this value is ignored.
- `flags` are sparse memory binding flags.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBind.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkExtent3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html), [VkImageSubresource](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [VkSparseImageMemoryBindInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBindInfo.html), [VkSparseMemoryBindFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlags.html)
