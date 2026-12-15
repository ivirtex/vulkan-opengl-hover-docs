[**VkHostAddressRangeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html) — Structure specifying a host address range

A host address range indicates a range of host memory.

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkHostAddressRangeEXT {
    void* address;
    size_t size;
} VkHostAddressRangeEXT;
```

## Members

- `address` is a host memory address.
- `size` is the size of the range.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [vkGetImageOpaqueCaptureDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageOpaqueCaptureDataEXT.html), [vkGetTensorOpaqueCaptureDataARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorOpaqueCaptureDataARM.html), [vkWriteResourceDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteResourceDescriptorsEXT.html), [vkWriteSamplerDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteSamplerDescriptorsEXT.html)
