[**VkPhysicalDeviceRobustness2FeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRobustness2FeaturesKHR.html) — Structure describing the out-of-bounds behavior for an implementation

The `VkPhysicalDeviceRobustness2FeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_robustness2
typedef struct VkPhysicalDeviceRobustness2FeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 robustBufferAccess2;
    VkBool32 robustImageAccess2;
    VkBool32 nullDescriptor;
} VkPhysicalDeviceRobustness2FeaturesKHR;
```

```c
// Provided by VK_EXT_robustness2
// Equivalent to VkPhysicalDeviceRobustness2FeaturesKHR
typedef VkPhysicalDeviceRobustness2FeaturesKHR VkPhysicalDeviceRobustness2FeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `robustBufferAccess2` enables [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access2) guarantees for shader buffer accesses.
- `robustImageAccess2` enables [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-image-access2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-image-access2) guarantees for shader image accesses.
- `nullDescriptor` indicates whether descriptors **can** be written with a [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) resource or view, which are considered valid to access and act as if the descriptor were bound to nothing.

## Description

If the `VkPhysicalDeviceRobustness2FeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceRobustness2FeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

### Valid Usage

- If `robustBufferAccess2` is enabled then [`robustBufferAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-robustBufferAccess) **must** also be enabled

## See Also

[VK\_EXT\_robustness2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_robustness2.html), [VK\_KHR\_robustness2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_robustness2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
