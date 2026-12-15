[**VkPhysicalDeviceDescriptorHeapFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapFeaturesEXT.html) — Structure describing support for descriptor heaps

The `VkPhysicalDeviceDescriptorHeapFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkPhysicalDeviceDescriptorHeapFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 descriptorHeap;
    VkBool32 descriptorHeapCaptureReplay;
} VkPhysicalDeviceDescriptorHeapFeaturesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `descriptorHeap` specifies whether [descriptor heaps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps) **can** be used.
- `descriptorHeapCaptureReplay` specifies whether [heap descriptors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-writing) **can** be captured and replayed.

## Description

If the `VkPhysicalDeviceDescriptorHeapFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceDescriptorHeapFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
