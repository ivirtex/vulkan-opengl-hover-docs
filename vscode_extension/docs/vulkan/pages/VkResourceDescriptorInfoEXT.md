[**VkResourceDescriptorInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html) — Structure describing a resource descriptor

`VkResourceDescriptorInfoEXT` is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkResourceDescriptorInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDescriptorType type;
    VkResourceDescriptorDataEXT data;
} VkResourceDescriptorInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` is the type of descriptor to get.
- `data` is a [VkResourceDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorDataEXT.html) union defining the properties of a resource descriptor according to `type`.

## Description

If `type` is [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), `data->pTexelBuffer` is used to construct the descriptor.

If `type` is [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_PARTITIONED\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), `data->pAddressRange` is used to construct the descriptor. For acceleration structures, the size of the range is not used by the descriptor, and **can** be set to 0. If a non-zero size is provided though, it **must** be a valid range.

> Applications may wish to provide a valid range as a way to check their own assumptions about the range they are binding; but it has no bearing on anything except validation. Implementations cannot make any assumptions based on the size of the provided range.

If `type` is [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_BLOCK\_MATCH\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_SAMPLE\_WEIGHT\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), `data->pImage` is used to construct the descriptor. If `type` is [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), `data->pTensorARM` is used to construct the descriptor.

If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, the corresponding element of `data` **may** be `NULL` to generate a null descriptor.

Applications **can** give resource descriptors a debug name in a similar way to naming an object, via the [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) structure. However, as there is no actual object, this structure **must** be passed via the `pNext` chain of this structure, with a `objectType` of [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) and a `objectHandle` of [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). The name is attached to the unique set of descriptor bits written by the implementation, and writing the same bits again with new debug info **may** rename the original descriptor.

> Implementations are not prevented from returning the same bits for different descriptors. This can result in multiple different resources mapping to the same name. A common case for this might be something like a uniform buffer and storage buffer with the same device address range.

If a descriptor becomes invalid due to the underlying resource becoming invalid, implementations **may** remove the name association.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html#_description)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkResourceDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorDataEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkWriteResourceDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteResourceDescriptorsEXT.html)
