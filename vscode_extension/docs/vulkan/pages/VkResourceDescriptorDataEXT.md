[**VkResourceDescriptorDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorDataEXT.html) — Union specifying resource descriptor types

The `VkResourceDescriptorDataEXT` union is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef union VkResourceDescriptorDataEXT {
    const VkImageDescriptorInfoEXT* pImage;
    const VkTexelBufferDescriptorInfoEXT* pTexelBuffer;
    const VkDeviceAddressRangeEXT* pAddressRange;
    const VkTensorViewCreateInfoARM* pTensorARM;
} VkResourceDescriptorDataEXT;
```

## Members

- `pImage` is a pointer to a [VkImageDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDescriptorInfoEXT.html) structure.
- `pTexelBuffer` is a pointer to a [VkTexelBufferDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTexelBufferDescriptorInfoEXT.html) structure.
- `pAddressRange` is a pointer to a [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) structure.
- `pTensorARM` is a pointer to a [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html) structure.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkImageDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDescriptorInfoEXT.html), [VkResourceDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html), [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html), [VkTexelBufferDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTexelBufferDescriptorInfoEXT.html)
