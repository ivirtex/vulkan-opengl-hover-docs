[**VkDescriptorMappingSourceConstantOffsetEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceConstantOffsetEXT.html) — Structure specifying mapping resources to a constant heap index

The `VkDescriptorMappingSourceConstantOffsetEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkDescriptorMappingSourceConstantOffsetEXT {
    uint32_t heapOffset;
    uint32_t heapArrayStride;
    const VkSamplerCreateInfo* pEmbeddedSampler;
    uint32_t samplerHeapOffset;
    uint32_t samplerHeapArrayStride;
} VkDescriptorMappingSourceConstantOffsetEXT;
```

## Members

- `heapOffset` is a constant byte offset added to the heap address for the mapped resource or sampler.
- `heapArrayStride` is a constant byte stride that multiplies the shader binding and array index.
- `pEmbeddedSampler` is an optional [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) structure specifying a sampler to embed into the shader, in place of looking the sampler up in a heap.
- `samplerHeapOffset` is used only when mapping a combined image sampler, used in place of `heapOffset` to retrieve the sampler.
- `samplerHeapArrayStride` is used only when mapping a combined image sampler, used in place of `heapArrayStride` to retrieve the sampler.

## Description

Resources using this mapping will be backed by a descriptor in the heap, at an offset calculated as

shaderIndex = (Binding - `firstBinding`) + arrayIndex

offset = heapOffset + (shaderIndex * heapArrayStride)

where Binding is the binding value in the shader, arrayIndex is the index into the array if the shader binding is declared as an array.

If the mapped resource is a `OpTypeSampledImage`, offset is instead calculated for the sampler as

offset = samplerHeapOffset + (shaderIndex * samplerHeapArrayStride)

If the mapped resource is a `OpTypeSampler` or `OpTypeSampledImage`, and `pEmbeddedSampler` is not `NULL`, the specified embedded sampler will be used rather than accessing the sampler heap.

### Valid Usage

- If `pEmbeddedSampler` is a valid pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), its `borderColor` **must** not be [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) or [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html)
- If `pEmbeddedSampler` is a valid pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), and there is a [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) structure in its `pNext` chain, its `objectType` **must** be [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- If `pEmbeddedSampler` is a valid pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`pNext` chain **must** not contain [VkOpaqueCaptureDescriptorDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDescriptorDataCreateInfoEXT.html)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
