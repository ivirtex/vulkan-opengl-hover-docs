[**VkTexelBufferDescriptorInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTexelBufferDescriptorInfoEXT.html) — Structure describing an image descriptor created from a buffer

`VkTexelBufferDescriptorInfoEXT` is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkTexelBufferDescriptorInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkFormat format;
    VkDeviceAddressRangeEXT addressRange;
} VkTexelBufferDescriptorInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `format` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the descriptor.
- `addressRange` is a [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) defining the range of data backing the descriptor.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkResourceDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorDataEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
