[**VK_KHR_variable_pointers**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_variable_pointers.html) — device extension

## Description

The `VK_KHR_variable_pointers` extension allows implementations to indicate their level of support for the `SPV_KHR_variable_pointers` SPIR-V extension. The SPIR-V extension allows shader modules to use invocation-private pointers into uniform and/or storage buffers, where the pointer values can be dynamic and non-uniform.

The `SPV_KHR_variable_pointers` extension introduces two capabilities. The first, `VariablePointersStorageBuffer`, **must** be supported by all implementations of this extension. The second, `VariablePointers`, is optional.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted, however support for the [`variablePointersStorageBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variablePointersStorageBuffer) feature is made optional. The original type, enum, and command names are still available as aliases of the core functionality.

## Promotion to Vulkan 1.4

If Vulkan 1.4 is supported, support for the [`variablePointers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variablePointers) and [`variablePointersStorageBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variablePointersStorageBuffer) features is required.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVariablePointerFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVariablePointerFeaturesKHR.html)
  - [VkPhysicalDeviceVariablePointersFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVariablePointersFeaturesKHR.html)

## New Enum Constants

- `VK_KHR_VARIABLE_POINTERS_EXTENSION_NAME`
- `VK_KHR_VARIABLE_POINTERS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VARIABLE\_POINTERS\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VARIABLE\_POINTER\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [`VariablePointers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-VariablePointers)
- [`VariablePointersStorageBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-VariablePointersStorageBuffer)
