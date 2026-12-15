[**VkDescriptorAddressInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorAddressInfoEXT.html) — Structure specifying descriptor buffer address info

Data describing a [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor is passed in a `VkDescriptorAddressInfoEXT` structure:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer
typedef struct VkDescriptorAddressInfoEXT {
    VkStructureType    sType;
    void*              pNext;
    VkDeviceAddress    address;
    VkDeviceSize       range;
    VkFormat           format;
} VkDescriptorAddressInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `address` is either `0` or a device address at an offset in a buffer, where the base address can be queried from [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html).
- `range` is the size in bytes of the buffer or buffer view used by the descriptor.
- `format` is the format of the data elements in the buffer view and is ignored for buffers.

### Valid Usage

- If `address` is not zero, and the descriptor is of type [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), then `format` **must** not be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is not enabled, `address` **must** not be zero
- If `address` is zero, `range` **must** be [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html)
- If `address` is not zero, `range` **must** not be [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html)
- If `address` is not zero, then `range` **must** be less than or equal to the size of the buffer containing `address` minus the offset of `address` from the base address of the buffer
- `range` **must** not be zero
- If Vulkan 1.3 is not supported and the [`ycbcr2plane444Formats`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-ycbcr2plane444Formats) feature is not enabled, `format` **must** not be [VK\_FORMAT\_G8\_B8R8\_2PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), or [VK\_FORMAT\_G16\_B16R16\_2PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, `address` **can** be zero. Loads from a null descriptor return zero values and stores and atomics to a null descriptor are discarded.

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
