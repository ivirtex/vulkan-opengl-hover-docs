[**VkPhysicalDeviceScalarBlockLayoutFeatures**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceScalarBlockLayoutFeatures.html) — Structure indicating support for scalar block layouts

The `VkPhysicalDeviceScalarBlockLayoutFeatures` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkPhysicalDeviceScalarBlockLayoutFeatures {
    VkStructureType sType;
    void* pNext;
    VkBool32 scalarBlockLayout;
} VkPhysicalDeviceScalarBlockLayoutFeatures;
```

```c
// Provided by VK_EXT_scalar_block_layout
// Equivalent to VkPhysicalDeviceScalarBlockLayoutFeatures
typedef VkPhysicalDeviceScalarBlockLayoutFeatures VkPhysicalDeviceScalarBlockLayoutFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `scalarBlockLayout` indicates that the implementation supports the layout of resource blocks in shaders using [scalar alignment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-alignment-requirements).

If the `VkPhysicalDeviceScalarBlockLayoutFeatures` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceScalarBlockLayoutFeatures`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_scalar\_block\_layout](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_scalar_block_layout.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
