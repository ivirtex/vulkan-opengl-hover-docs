[**VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT.html) — Structure describing features supported by VK_EXT_shader_atomic_float2

The [VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT.html) structure is defined as:

```c
// Provided by VK_EXT_shader_atomic_float2
typedef struct VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 shaderBufferFloat16Atomics;
    VkBool32 shaderBufferFloat16AtomicAdd;
    VkBool32 shaderBufferFloat16AtomicMinMax;
    VkBool32 shaderBufferFloat32AtomicMinMax;
    VkBool32 shaderBufferFloat64AtomicMinMax;
    VkBool32 shaderSharedFloat16Atomics;
    VkBool32 shaderSharedFloat16AtomicAdd;
    VkBool32 shaderSharedFloat16AtomicMinMax;
    VkBool32 shaderSharedFloat32AtomicMinMax;
    VkBool32 shaderSharedFloat64AtomicMinMax;
    VkBool32 shaderImageFloat32AtomicMinMax;
    VkBool32 sparseImageFloat32AtomicMinMax;
} VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `shaderBufferFloat16Atomics` indicates whether shaders **can** perform 16-bit floating-point load, store, and exchange atomic operations on storage buffers.
- `shaderBufferFloat16AtomicAdd` indicates whether shaders **can** perform 16-bit floating-point add atomic operations on storage buffers.
- `shaderBufferFloat16AtomicMinMax` indicates whether shaders **can** perform 16-bit floating-point min and max atomic operations on storage buffers.
- `shaderBufferFloat32AtomicMinMax` indicates whether shaders **can** perform 32-bit floating-point min and max atomic operations on storage buffers.
- `shaderBufferFloat64AtomicMinMax` indicates whether shaders **can** perform 64-bit floating-point min and max atomic operations on storage buffers.
- `shaderSharedFloat16Atomics` indicates whether shaders **can** perform 16-bit floating-point load, store, and exchange atomic operations on shared and payload memory.
- `shaderSharedFloat16AtomicAdd` indicates whether shaders **can** perform 16-bit floating-point add atomic operations on shared and payload memory.
- `shaderSharedFloat16AtomicMinMax` indicates whether shaders **can** perform 16-bit floating-point min and max atomic operations on shared and payload memory.
- `shaderSharedFloat32AtomicMinMax` indicates whether shaders **can** perform 32-bit floating-point min and max atomic operations on shared and payload memory.
- `shaderSharedFloat64AtomicMinMax` indicates whether shaders **can** perform 64-bit floating-point min and max atomic operations on shared and payload memory.
- `shaderImageFloat32AtomicMinMax` indicates whether shaders **can** perform 32-bit floating-point min and max atomic image operations.
- `sparseImageFloat32AtomicMinMax` indicates whether 32-bit floating-point min and max atomic operations **can** be used on sparse images.

If the `VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceShaderAtomicFloat2FeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_shader\_atomic\_float2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_atomic_float2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
