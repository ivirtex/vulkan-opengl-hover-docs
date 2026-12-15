[**VkDescriptorMappingSourceIndirectIndexEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexEXT.html) — Structure specifying mapping resources to a heap index in indirect data

The `VkDescriptorMappingSourceIndirectIndexEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkDescriptorMappingSourceIndirectIndexEXT {
    uint32_t heapOffset;
    uint32_t pushOffset;
    uint32_t addressOffset;
    uint32_t heapIndexStride;
    uint32_t heapArrayStride;
    const VkSamplerCreateInfo* pEmbeddedSampler;
    VkBool32 useCombinedImageSamplerIndex;
    uint32_t samplerHeapOffset;
    uint32_t samplerPushOffset;
    uint32_t samplerAddressOffset;
    uint32_t samplerHeapIndexStride;
    uint32_t samplerHeapArrayStride;
} VkDescriptorMappingSourceIndirectIndexEXT;
```

## Members

- `heapOffset` is a constant byte offset added to the heap address for the mapped resource or sampler.
- `pushOffset` is an offset into push data where the indirect address will be.
- `addressOffset` is an index into the address in push data where an index into the heap for the mapped resource will be retrieved.
- `heapIndexStride` is a constant byte stride that multiplies the index in indirect data.
- `heapArrayStride` is a constant byte stride that multiplies the shader binding and array index.
- `pEmbeddedSampler` is an optional [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) structure specifying a sampler to embed into the shader, in place of looking the sampler up in a heap.
- `useCombinedImageSamplerIndex` specifies whether the generated index value will be decoded as two packed indices if the mapped resource is an `OpTypeSampledImage`.
- `samplerHeapOffset` is used only when mapping a combined image sampler, used in place of `heapOffset` to retrieve the sampler.
- `samplerPushOffset` is used only when mapping a combined image sampler, used in place of `pushOffset` to retrieve the sampler.
- `samplerAddressOffset` is used only when mapping a combined image sampler, used in place of `addressOffset` to retrieve the sampler.
- `samplerHeapIndexStride` is used only when mapping a combined image sampler, used in place of `heapIndexStride` to retrieve the sampler.
- `samplerHeapArrayStride` is used only when mapping a combined image sampler, used in place of `heapArrayStride` to retrieve the sampler.

## Description

Resources using this mapping will be backed by a descriptor in the heap, at an offset calculated as

uint32\_t \*indirectAddress = ((VkDeviceAddress\*)pPushData)\[pushOffset/8]

indirectIndex = indirectAddress\[(addressOffset / 4)]

shaderIndex = (Binding - firstBinding) + arrayIndex

offset = heapOffset + (indirectIndex × heapIndexStride) + (shaderIndex × heapArrayStride)

where Binding is the binding value in the shader, arrayIndex is the index into the array if the shader binding is declared as an array, and pPushData is the total set of push data specified by [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html). The value of the address in push data **must** be a multiple of 4. Index reads through indirectAddress are performed as non-volatile uniform buffer reads, and can be synchronized using [VK\_ACCESS\_2\_UNIFORM\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html). The value in memory **must** remain static while any shader invocation using this mapping is in flight to avoid a data race.

If the mapped resource is a `OpTypeSampledImage`, offset is instead calculated for the sampler as

uint32\_t \*samplerIndirectAddress = ((VkDeviceAddress\*)pPushData)\[samplerPushOffset/8]

samplerIndirectIndex = samplerIndirectAddress\[(samplerAddressOffset / 4)]

offset = samplerHeapOffset + (samplerIndirectIndex × samplerHeapIndexStride) + (shaderIndex × samplerHeapArrayStride)

If `useCombinedImageSamplerIndex` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), and the mapped resource is a `OpTypeSampledImage`, indirectIndex and samplerIndirectIndex in the above equations are instead calculated as

indirectIndex = indirectAddress\[addressOffset/4] &amp; 0xFFFFF

samplerIndirectIndex = indirectAddress\[addressOffset/4] &gt;&gt; 20) &amp; 0xFFF

If the mapped resource is a `OpTypeSampler` or `OpTypeSampledImage`, and `pEmbeddedSampler` is not `NULL`, the specified embedded sampler will be used rather than accessing the sampler heap.

### Valid Usage

- `pushOffset` **must** be a multiple of 8
- `pushOffset` **must** be less than or equal to `maxPushDataSize` - 8
- `addressOffset` **must** be a multiple of 4

<!--THE END-->

- If `pEmbeddedSampler` is a valid pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), its `borderColor` **must** not be [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) or [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html)
- If `pEmbeddedSampler` is a valid pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), and there is a [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) structure in its `pNext` chain, its `objectType` **must** be [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- If `pEmbeddedSampler` is a valid pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`pNext` chain **must** not contain [VkOpaqueCaptureDescriptorDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDescriptorDataCreateInfoEXT.html)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
