[**VkDescriptorMappingSourceIndirectAddressEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectAddressEXT.html) — Structure specifying mapping a uniform buffer to an address specified indirectly

The `VkDescriptorMappingSourceIndirectAddressEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkDescriptorMappingSourceIndirectAddressEXT {
    uint32_t pushOffset;
    uint32_t addressOffset;
} VkDescriptorMappingSourceIndirectAddressEXT;
```

## Members

- `pushOffset` is a byte offset into push data where an indirect address containing the address for the mapped resource will be retrieved.
- `addressOffset` is a byte offset into the indirect address where the address for the mapped resource will be retrieved.

## Description

Accessing data via the mapped resource in the shader will access data backing the address specified in the indirect address at the supplied offset:

indirectAddress = ((VkDeviceAddress\*)pPushData)\[pushOffset/8]

resourceAddress = ((VkDeviceAddress\*)indirectAddress)\[addressOffset/8]

where pPushData is the total set of push data specified by [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html). Reads through indirectAddress are performed as non-volatile uniform buffer reads, and can be synchronized using [VK\_ACCESS\_2\_UNIFORM\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html). Shader reads through resourceAddress are performed according to the mapped resource. If the shader resource is an acceleration structure, the address **must** be a valid acceleration structure address.

### Valid Usage

- `pushOffset` **must** be a multiple of 8
- `pushOffset` **must** be less than or equal to `maxPushDataSize` - 8
- `addressOffset` **must** be a multiple of 8

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html)
