[**VkPhysicalDeviceImageProcessing3FeaturesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageProcessing3FeaturesQCOM.html) — Structure describing image processing features that can be supported by an implementation

The `VkPhysicalDeviceImageProcessing3FeaturesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_image_processing3
typedef struct VkPhysicalDeviceImageProcessing3FeaturesQCOM {
    VkStructureType sType;
    void* pNext;
    VkBool32 imageGatherLinear;
    VkBool32 imageGatherExtendedModes;
    VkBool32 blockMatchExtendedClampToEdge;
} VkPhysicalDeviceImageProcessing3FeaturesQCOM;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageGatherLinear` indicates that the implementation supports shader modules that declare the `ImageGatherLinearQCOM` capability.
- `imageGatherExtendedModes` indicates that the implementation supports shader modules that declare the `ImageGatherExtendedModesQCOM` capability.
- `blockMatchExtendedClampToEdge` indicates that the implementation extends support for [VK\_SAMPLER\_ADDRESS\_MODE\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) to both input images of all [block matching operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-blockmatch).

## Description

If the `VkPhysicalDeviceImageProcessing3FeaturesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceImageProcessing3FeaturesQCOM`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_QCOM\_image\_processing3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing3.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
