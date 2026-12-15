[**VK_EXT_vertex_address_binding_unrestricted**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_vertex_address_binding_unrestricted.html) — device extension

## Description

When optimizing vertex attribute updates for a draw command which reads only from the updated offset, attribute data can be split off into a separate buffer for that draw. For this scenario, the vertex buffer data can be bound using `vkCmdBindVertexBuffers3KHR` such that only the effective offset read during vertex processing is non-negative in order to reduce memory because the calculated draw-time parameters will access valid data. Using this extension disables address validation for this scenario.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAddressBindingUnrestrictedFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_VERTEX_ADDRESS_BINDING_UNRESTRICTED_EXTENSION_NAME`
- `VK_EXT_VERTEX_ADDRESS_BINDING_UNRESTRICTED_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VERTEX\_ADDRESS\_BINDING\_UNRESTRICTED\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
