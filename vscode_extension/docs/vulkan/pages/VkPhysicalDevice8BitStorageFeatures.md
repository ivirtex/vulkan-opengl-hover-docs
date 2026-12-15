[**VkPhysicalDevice8BitStorageFeatures**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice8BitStorageFeatures.html) — Structure describing features supported by VK_KHR_8bit_storage

The [VkPhysicalDevice8BitStorageFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice8BitStorageFeatures.html) structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkPhysicalDevice8BitStorageFeatures {
    VkStructureType sType;
    void* pNext;
    VkBool32 storageBuffer8BitAccess;
    VkBool32 uniformAndStorageBuffer8BitAccess;
    VkBool32 storagePushConstant8;
} VkPhysicalDevice8BitStorageFeatures;
```

```c
// Provided by VK_KHR_8bit_storage
// Equivalent to VkPhysicalDevice8BitStorageFeatures
typedef VkPhysicalDevice8BitStorageFeatures VkPhysicalDevice8BitStorageFeaturesKHR;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `storageBuffer8BitAccess` indicates whether objects in the `StorageBuffer`, `ShaderRecordBufferKHR`, or `PhysicalStorageBuffer` storage class with the `Block` decoration **can** have 8-bit integer members. If this feature is not enabled, 8-bit integer members **must** not be used in such objects unless the [`shaderUntypedPointers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderUntypedPointers) feature is enabled and they are accessed in 32-bit multiples or 16-bit multiples if the [`storageBuffer16BitAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extension-features-storageBuffer16BitAccess) feature is enabled. This also indicates whether shader modules **can** declare the `StorageBuffer8BitAccess` capability.
- `uniformAndStorageBuffer8BitAccess` indicates whether objects in the `Uniform` storage class with the `Block` decoration **can** have 8-bit integer members. If this feature is not enabled, 8-bit integer members **must** not be used in such objects unless the [`shaderUntypedPointers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderUntypedPointers) feature is enabled and they are accessed in 32-bit multiples or 16-bit multiples if the [`uniformAndStorageBuffer16BitAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extension-features-uniformAndStorageBuffer16BitAccess) feature is enabled. This also indicates whether shader modules **can** declare the `UniformAndStorageBuffer8BitAccess` capability.
- `storagePushConstant8` indicates whether objects in the `PushConstant` storage class **can** have 8-bit integer members. If this feature is not enabled, 8-bit integer members **must** not be used in such objects unless the [`shaderUntypedPointers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderUntypedPointers) feature is enabled and they are accessed in 32-bit multiples or 16-bit multiples if the [`storagePushConstant16`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extension-features-storagePushConstant16) feature is enabled. This also indicates whether shader modules **can** declare the `StoragePushConstant8` capability.

If the `VkPhysicalDevice8BitStorageFeatures` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDevice8BitStorageFeatures`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_8bit\_storage](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_8bit_storage.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
