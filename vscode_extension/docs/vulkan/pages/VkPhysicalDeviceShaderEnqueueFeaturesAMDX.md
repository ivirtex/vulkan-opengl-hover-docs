[**VkPhysicalDeviceShaderEnqueueFeaturesAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderEnqueueFeaturesAMDX.html) — Structure describing whether shader enqueue within execution graphs is supported by the implementation

The `VkPhysicalDeviceShaderEnqueueFeaturesAMDX` structure is defined as:

```c
// Provided by VK_AMDX_shader_enqueue
typedef struct VkPhysicalDeviceShaderEnqueueFeaturesAMDX {
    VkStructureType sType;
    void* pNext;
    VkBool32 shaderEnqueue;
    VkBool32 shaderMeshEnqueue;
} VkPhysicalDeviceShaderEnqueueFeaturesAMDX;
```

## Members

This structure describes the following feature:

- `shaderEnqueue` indicates whether the implementation supports [execution graphs](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#executiongraphs).
- `shaderMeshEnqueue` indicates whether the implementation supports [mesh nodes in execution graphs](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#executiongraphs-meshnodes).

## Description

If the `VkPhysicalDeviceShaderEnqueueFeaturesAMDX` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceShaderEnqueueFeaturesAMDX`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
