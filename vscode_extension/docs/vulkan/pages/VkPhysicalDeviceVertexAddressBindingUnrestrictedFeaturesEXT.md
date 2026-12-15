[**VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT.html) — Structure describing support for unrestricted vertex address binding

The `VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_vertex_address_binding_unrestricted
typedef struct VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 vertexAddressBindingUnrestricted;
} VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vertexAddressBindingUnrestricted` specifies whether the implementation supports using [vkCmdBindVertexBuffers3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers3KHR.html) to bind vertex buffer addresses without bounds checking.

## Description

If the `VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_vertex\_address\_binding\_unrestricted](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_vertex_address_binding_unrestricted.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
