[**VkPhysicalDeviceShaderUntypedPointersFeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderUntypedPointersFeaturesKHR.html) — Structure describing support for untyped pointers in shaders by an implementation

The `VkPhysicalDeviceShaderUntypedPointersFeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_shader_untyped_pointers
typedef struct VkPhysicalDeviceShaderUntypedPointersFeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 shaderUntypedPointers;
} VkPhysicalDeviceShaderUntypedPointersFeaturesKHR;
```

## Members

The members of `VkPhysicalDeviceShaderUntypedPointersFeaturesKHR` describe the following features:

## Description

- `shaderUntypedPointers` specifies whether shader modules **can** declare the `UntypedPointersKHR` capability and untyped pointers in any [explicitly laid out storage class](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-resources-layout).

If the `VkPhysicalDeviceShaderUntypedPointersFeaturesKHR` structure is included in the `pNext` chain of [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), it is filled with values indicating whether the features are supported. `VkPhysicalDeviceShaderUntypedPointersFeaturesKHR` **can** also be included in the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) to enable the features.

## See Also

[VK\_KHR\_shader\_untyped\_pointers](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_untyped_pointers.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
