package radioconn

import (
	"github.com/lmatte7/gomesh/github.com/meshtastic/gomeshproto"
	"google.golang.org/protobuf/proto"
)

var MeshtasticNodes = map[uint32]MeshtasticNodeName{}

// Get node's infos
func getNodeInfos(response *gomeshproto.FromRadio) bool {
	// la radio annonce un nœud qu'elle connaît
	if node := response.GetNodeInfo(); node != nil {
		saveNode(node.GetNum(), node.GetUser())
		return true
	}

	// un nœud diffuse son identité sur le mesh
	packet := response.GetPacket()
	if packet.GetDecoded().GetPortnum() == gomeshproto.PortNum_NODEINFO_APP {
		var user gomeshproto.User
		if err := proto.Unmarshal(packet.GetDecoded().GetPayload(), &user); err == nil {
			saveNode(packet.GetFrom(), &user)
		}
		return true
	}
	//TODO: Radio's Role !

	return false
}

// Save node's infos in a var
func saveNode(id uint32, user *gomeshproto.User) {
	MeshtasticNodes[id] = MeshtasticNodeName{
		Id:    id,
		Short: user.GetShortName(),
		Long:  user.GetLongName(),
	}
}
