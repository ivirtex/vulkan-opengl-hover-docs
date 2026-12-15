[**VkHostAddressRangeConstEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeConstEXT.html) — Structure specifying a constant host address range

A constant host address range indicates a range of host memory that cannot be altered.

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkHostAddressRangeConstEXT {
    const void* address;
    size_t size;
} VkHostAddressRangeConstEXT;
```

## Members

- `address` is a read-only host memory address.
- `size` is the size of the range.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkOpaqueCaptureDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDataCreateInfoEXT.html), [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html)
